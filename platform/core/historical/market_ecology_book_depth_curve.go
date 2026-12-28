package historical

import (
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"
)

const R275MaxLevels = 10000
const R275MaxBands = 1024
const R275MaxBP = 1000000

type R275DepthLevel struct {
	Price float64
	Qty   int
}
type DepthBucket struct {
	Index    int
	Qty      int
	Notional float64
}
type R275Envelope struct {
	Scope, Source, Venue, Asset, Version, BaseUnit, QuoteUnit, PriceUnit, QuantityUnit string
	FrozenAt, Cutoff                                                                   time.Time
	LotSize                                                                            float64
	BandsBP                                                                            []int
	ExpectedBids, ExpectedAsks                                                         int
}
type R275Snapshot struct {
	Scope, Source, Venue, Asset, Version, BaseUnit, QuoteUnit, PriceUnit, QuantityUnit string
	EventAt, AvailableAt                                                               time.Time
	LotSize                                                                            float64
	Bids, Asks                                                                         []R275DepthLevel
}
type R275Band struct {
	BP                               int
	BidQty, AskQty                   int
	BidNotional, AskNotional         float64
	BidRangeCovered, AskRangeCovered bool
}
type R275Report struct {
	Scope, Source, Venue, Asset, Version, BaseUnit, QuoteUnit, PriceUnit, QuantityUnit string
	FrozenAt, Cutoff, EventAt, AvailableAt                                             time.Time
	LotSize                                                                            float64
	// Exact midpoint used for all band comparisons, and whether the float view rounded.
	MidExact                                               string
	MidRounded                                             bool
	Status                                                 string
	Mid                                                    float64
	ExpectedBids, ExpectedAsks, ObservedBids, ObservedAsks int
	Bands                                                  []R275Band
	ActualExecutionVerified                                bool
}

func r275Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func r275ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func r275UTC(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Unix() >= 0 && time.Unix(0, t.UnixNano()).UTC().Equal(t)
}
func r275Float(x *big.Rat) (float64, error) {
	v, _ := x.Float64()
	if !r275Finite(v) || (v == 0 && x.Sign() != 0) {
		return 0, fmt.Errorf("R275 unrepresentable")
	}
	return v, nil
}
func r275Side(levels []R275DepthLevel, bid bool) error {
	if len(levels) > R275MaxLevels {
		return fmt.Errorf("R275 level cap")
	}
	for i, l := range levels {
		if !r275Finite(l.Price) || l.Price <= 0 || l.Qty <= 0 {
			return fmt.Errorf("R275 invalid level")
		}
		if i > 0 && ((bid && l.Price >= levels[i-1].Price) || (!bid && l.Price <= levels[i-1].Price)) {
			return fmt.Errorf("R275 duplicate or unordered level")
		}
	}
	return nil
}
func r275Distance(mid *big.Rat, price float64) *big.Rat {
	v := new(big.Rat).Sub(new(big.Rat).SetFloat64(price), mid)
	v.Abs(v)
	v.Mul(v, big.NewRat(10000, 1))
	return v.Quo(v, mid)
}
func r275Bands(bids, asks []R275DepthLevel, bands []int, lot float64) (float64, []R275Band, error) {
	if len(bids) == 0 || len(asks) == 0 || bids[0].Price >= asks[0].Price {
		return 0, nil, fmt.Errorf("R275 missing or crossed sides")
	}
	if len(bands) == 0 || len(bands) > R275MaxBands {
		return 0, nil, fmt.Errorf("R275 band cap")
	}
	for i, b := range bands {
		if b <= 0 || b > R275MaxBP || (i > 0 && b <= bands[i-1]) {
			return 0, nil, fmt.Errorf("R275 invalid bands")
		}
	}
	mid := new(big.Rat).Add(new(big.Rat).SetFloat64(bids[0].Price), new(big.Rat).SetFloat64(asks[0].Price))
	mid.Quo(mid, big.NewRat(2, 1))
	m, e := r275Float(mid)
	if e != nil {
		return 0, nil, e
	}
	// Exact comparison and sums preserve equal boundaries and avoid overflow in price*quantity.
	side := func(levels []R275DepthLevel) ([]DepthBucket, []bool, error) {
		ds := make([]*big.Rat, len(levels))
		for i, l := range levels {
			ds[i] = r275Distance(mid, l.Price)
		}
		out := make([]DepthBucket, len(bands))
		covered := make([]bool, len(bands))
		count, qty := 0, 0
		total := new(big.Rat)
		lrat := new(big.Rat).SetFloat64(lot)
		for i, b := range bands {
			bound := big.NewRat(int64(b), 1)
			for count < len(levels) && ds[count].Cmp(bound) <= 0 {
				l := levels[count]
				if l.Qty > int(^uint(0)>>1)-qty {
					return nil, nil, fmt.Errorf("R275 quantity overflow")
				}
				qty += l.Qty
				n := new(big.Rat).Mul(new(big.Rat).SetFloat64(l.Price), big.NewRat(int64(l.Qty), 1))
				n.Mul(n, lrat)
				total.Add(total, n)
				count++
			}
			v, e := r275Float(total)
			if e != nil {
				return nil, nil, e
			}
			out[i] = DepthBucket{i, qty, v}
			covered[i] = ds[len(ds)-1].Cmp(bound) >= 0
		}
		return out, covered, nil
	}
	b, bc, e := side(bids)
	if e != nil {
		return 0, nil, e
	}
	a, ac, e := side(asks)
	if e != nil {
		return 0, nil, e
	}
	out := make([]R275Band, len(bands))
	for i, x := range bands {
		out[i] = R275Band{x, b[i].Qty, a[i].Qty, b[i].Notional, a[i].Notional, bc[i], ac[i]}
	}
	return m, out, nil
}

// ComputeDepthCurve is a legacy ordinal helper, not a PIT snapshot. Each index
// i is cumulative through inclusive (i+1)*intervalBP, common to both sides.
func ComputeDepthCurve(bids, asks []R275DepthLevel, intervalBP int) (float64, []DepthBucket, []DepthBucket, error) {
	if intervalBP <= 0 || intervalBP > R275MaxBP || len(bids) == 0 || len(asks) == 0 {
		return 0, nil, nil, fmt.Errorf("R275 missing side or bad interval")
	}
	if e := r275Side(bids, true); e != nil {
		return 0, nil, nil, e
	}
	if e := r275Side(asks, false); e != nil {
		return 0, nil, nil, e
	}
	if bids[0].Price >= asks[0].Price {
		return 0, nil, nil, fmt.Errorf("R275 crossed")
	}
	mid := new(big.Rat).Add(new(big.Rat).SetFloat64(bids[0].Price), new(big.Rat).SetFloat64(asks[0].Price))
	mid.Quo(mid, big.NewRat(2, 1))
	max := r275Distance(mid, bids[len(bids)-1].Price)
	if x := r275Distance(mid, asks[len(asks)-1].Price); x.Cmp(max) > 0 {
		max = x
	}
	bands := []int{}
	for i := 1; i <= R275MaxBands && i <= R275MaxBP/intervalBP; i++ {
		b := i * intervalBP
		bands = append(bands, b)
		if max.Cmp(big.NewRat(int64(b), 1)) <= 0 {
			break
		}
	}
	if len(bands) == 0 || max.Cmp(big.NewRat(int64(bands[len(bands)-1]), 1)) > 0 {
		return 0, nil, nil, fmt.Errorf("R275 band envelope exceeded")
	}
	m, curve, e := r275Bands(bids, asks, bands, 1)
	if e != nil {
		return 0, nil, nil, e
	}
	b, a := make([]DepthBucket, len(curve)), make([]DepthBucket, len(curve))
	for i, x := range curve {
		b[i] = DepthBucket{i, x.BidQty, x.BidNotional}
		a[i] = DepthBucket{i, x.AskQty, x.AskNotional}
	}
	return m, b, a, nil
}

// R275VisibleDepth describes only caller-frozen synthetic visible L2; it never
// claims fill capacity, execution, source rights or a fully observed market.
func R275VisibleDepth(p R275Envelope, s R275Snapshot) (R275Report, error) {
	fail := func(msg string) (R275Report, error) { return R275Report{Status: "INVALID"}, fmt.Errorf("R275 %s", msg) }
	for _, x := range []string{p.Source, p.Venue, p.Asset, p.Version, p.BaseUnit, p.QuoteUnit} {
		if !r275ID(x) {
			return fail("invalid identity")
		}
	}
	if p.Scope != "SYNTHETIC_OFFLINE" || p.BaseUnit == p.QuoteUnit || p.PriceUnit != p.QuoteUnit+"/"+p.BaseUnit || p.QuantityUnit != "BASE_LOTS" || !r275Finite(p.LotSize) || p.LotSize <= 0 || !r275UTC(p.FrozenAt) || !r275UTC(p.Cutoff) || p.FrozenAt.After(p.Cutoff) || p.ExpectedBids < 0 || p.ExpectedAsks < 0 || p.ExpectedBids > R275MaxLevels || p.ExpectedAsks > R275MaxLevels || len(p.BandsBP) == 0 || len(p.BandsBP) > R275MaxBands {
		return fail("invalid plan")
	}
	for i, b := range p.BandsBP {
		if b <= 0 || b > R275MaxBP || (i > 0 && b <= p.BandsBP[i-1]) {
			return fail("invalid bands")
		}
	}
	if s.Scope != p.Scope || s.Source != p.Source || s.Venue != p.Venue || s.Asset != p.Asset || s.Version != p.Version || s.BaseUnit != p.BaseUnit || s.QuoteUnit != p.QuoteUnit || s.PriceUnit != p.PriceUnit || s.QuantityUnit != p.QuantityUnit || s.LotSize != p.LotSize || !r275UTC(s.EventAt) || !r275UTC(s.AvailableAt) || s.EventAt.Before(p.FrozenAt) || s.AvailableAt.Before(s.EventAt) || s.AvailableAt.After(p.Cutoff) || len(s.Bids) > p.ExpectedBids || len(s.Asks) > p.ExpectedAsks {
		return fail("mismatched or future snapshot")
	}
	if e := r275Side(s.Bids, true); e != nil {
		return fail(e.Error())
	}
	if e := r275Side(s.Asks, false); e != nil {
		return fail(e.Error())
	}
	if len(s.Bids) > 0 && len(s.Asks) > 0 && s.Bids[0].Price >= s.Asks[0].Price {
		return fail("crossed")
	}
	r := R275Report{Status: "UNKNOWN_INCOMPLETE_SNAPSHOT",
		Scope: p.Scope, Source: p.Source, Venue: p.Venue, Asset: p.Asset, Version: p.Version, BaseUnit: p.BaseUnit, QuoteUnit: p.QuoteUnit, PriceUnit: p.PriceUnit, QuantityUnit: p.QuantityUnit, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, EventAt: s.EventAt, AvailableAt: s.AvailableAt, LotSize: p.LotSize, ExpectedBids: p.ExpectedBids, ExpectedAsks: p.ExpectedAsks, ObservedBids: len(s.Bids), ObservedAsks: len(s.Asks)}
	if len(s.Bids) == 0 || len(s.Asks) == 0 || len(s.Bids) != p.ExpectedBids || len(s.Asks) != p.ExpectedAsks {
		return r, nil
	}
	m, curve, e := r275Bands(s.Bids, s.Asks, p.BandsBP, p.LotSize)
	if e != nil {
		return fail(e.Error())
	}
	r.Status = "SYNTHETIC_VISIBLE_DEPTH_ONLY"
	r.Mid = m
	exact := new(big.Rat).Add(new(big.Rat).SetFloat64(s.Bids[0].Price), new(big.Rat).SetFloat64(s.Asks[0].Price))
	exact.Quo(exact, big.NewRat(2, 1))
	r.MidExact = exact.RatString()
	r.MidRounded = exact.Cmp(new(big.Rat).SetFloat64(m)) != 0
	r.Bands = curve
	return r, nil
}
