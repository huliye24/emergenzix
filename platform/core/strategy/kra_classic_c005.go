package strategy

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"sort"
	"unicode/utf8"
)

type T900x320SymbolData struct {
	Symbol string
	Prices []float64
}

// Legacy positional synthetic helper. All series must have an identical
// caller-aligned length and complete coverage. Relative ranking uses exact
// price ratios; missing or invalid input yields no ranking, not survivors.
func T900x320CrossSectionRelativeStrengthMomentum(symbols []T900x320SymbolData, period int) []string {
	empty := []string{}
	if period <= 0 || period > 4096 || len(symbols) < 2 || len(symbols) > 1024 {
		return empty
	}
	n := len(symbols[0].Prices)
	if n <= period || n > 4097 {
		return empty
	}
	type item struct {
		id string
		r  *big.Rat
	}
	arr := make([]item, 0, len(symbols))
	seen := map[string]bool{}
	for _, s := range symbols {
		if len(s.Symbol) < 1 || len(s.Symbol) > 128 || !utf8.ValidString(s.Symbol) || seen[s.Symbol] || len(s.Prices) != n {
			return empty
		}
		seen[s.Symbol] = true
		for _, p := range s.Prices {
			if p <= 0 || math.IsNaN(p) || math.IsInf(p, 0) {
				return empty
			}
		}
		r := new(big.Rat).Quo(new(big.Rat).SetFloat64(s.Prices[n-1]), new(big.Rat).SetFloat64(s.Prices[n-1-period]))
		arr = append(arr, item{s.Symbol, r})
	}
	sort.Slice(arr, func(i, j int) bool {
		cmp := arr[i].r.Cmp(arr[j].r)
		if cmp == 0 {
			return arr[i].id < arr[j].id
		}
		return cmp > 0
	})
	out := make([]string, len(arr))
	for i, v := range arr {
		out[i] = v.id
	}
	return out
}

type C005Plan struct {
	Scope, Dataset, Version, Source, Unit string
	FrozenAt, Start, End, Cutoff          int64
	Assets                                []string
}
type C005Receipt struct {
	PlanSHA, Asset                   string
	EventAt, AvailableAt, PriceTicks int64
}
type C005Row struct {
	Asset, Status          string
	ReturnNum, ReturnDen   int64
	Rank                   int
	ReturnKnown, RankKnown bool
}
type C005Report struct {
	PlanSHA, Status, Source, Economics string
	Expected, Known, Missing, Pending  int
	Rows                               []C005Row
	Ranked                             bool
	ActualVerified                     bool
}

func C005PlanSHA(p C005Plan) string {
	if p.Scope != "SYNTHETIC_HOLDOUT" || p.Unit != "PRICE_TICKS" || p.FrozenAt <= 0 || p.Start <= p.FrozenAt || p.End <= p.Start || p.Cutoff < p.FrozenAt || len(p.Assets) < 2 || len(p.Assets) > 1024 {
		return ""
	}
	valid := func(s string) bool { return len(s) > 0 && len(s) <= 128 && utf8.ValidString(s) }
	for _, s := range []string{p.Dataset, p.Version, p.Source} {
		if !valid(s) {
			return ""
		}
	}
	seen := map[string]bool{}
	for _, s := range p.Assets {
		if !valid(s) || seen[s] {
			return ""
		}
		seen[s] = true
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// Cross-sectional return ranking is only produced for complete point-in-time
// coverage of a fixed asset universe. Returns are exact integer rational
// differences over positive start prices. Rank is competition rank (1,1,3)
// and output rows retain frozen order. Missing and pending identities remain
// visible; no renormalizing survivor subset or realized profit is claimed.
func C005Evaluate(p C005Plan, receipts []C005Receipt) (C005Report, error) {
	var z C005Report
	h := C005PlanSHA(p)
	n := len(p.Assets)
	if h == "" || len(receipts) > 4*n {
		return z, fmt.Errorf("invalid frozen protocol")
	}
	byAsset := map[string]int{}
	for i, a := range p.Assets {
		byAsset[a] = i
	}
	type prices struct{ start, end int64 }
	data := make([]prices, n)
	for _, r := range receipts {
		if r.AvailableAt > p.Cutoff {
			continue
		}
		if r.PlanSHA != h || len(r.Asset) < 1 || len(r.Asset) > 128 || !utf8.ValidString(r.Asset) || r.AvailableAt < r.EventAt || r.PriceTicks < 1 || r.PriceTicks > 1000000000 || (r.EventAt != p.Start && r.EventAt != p.End) {
			return z, fmt.Errorf("invalid timely receipt")
		}
		i, ok := byAsset[r.Asset]
		if !ok {
			return z, fmt.Errorf("foreign asset")
		}
		ptr := &data[i].start
		if r.EventAt == p.End {
			ptr = &data[i].end
		}
		if *ptr != 0 {
			return z, fmt.Errorf("duplicate point")
		}
		*ptr = r.PriceTicks
	}
	r := C005Report{PlanSHA: h, Expected: n, Source: "CALLER_SYNTHETIC_UNVERIFIED", Economics: "RETURN_RANK_ONLY_NO_EXECUTION_COST_REALIZED_RETURN_OR_TAIL"}
	for i, a := range p.Assets {
		x := data[i]
		row := C005Row{Asset: a, Status: "UNKNOWN"}
		if x.start > 0 && x.end > 0 {
			row.ReturnKnown = true
			row.ReturnNum = x.end - x.start
			row.ReturnDen = x.start
			row.Status = "RETURN_ONLY"
			r.Known++
		} else if (x.start == 0 && p.Start <= p.Cutoff) || (x.end == 0 && p.End <= p.Cutoff) {
			r.Missing++
		} else {
			row.Status = "PENDING"
			r.Pending++
		}
		r.Rows = append(r.Rows, row)
	}
	if r.Missing > 0 {
		r.Status = "UNKNOWN_INCOMPLETE_UNIVERSE"
		return r, nil
	}
	if r.Pending > 0 {
		r.Status = "PENDING"
		return r, nil
	}
	// Bounded ticks <=1e9 ensure signed cross-products fit int64 exactly.
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	cmp := func(i, j int) int64 {
		a, b := r.Rows[i], r.Rows[j]
		return a.ReturnNum*b.ReturnDen - b.ReturnNum*a.ReturnDen
	}
	sort.Slice(idx, func(i, j int) bool {
		c := cmp(idx[i], idx[j])
		if c == 0 {
			return r.Rows[idx[i]].Asset < r.Rows[idx[j]].Asset
		}
		return c > 0
	})
	rank := 1
	for i, pos := range idx {
		if i > 0 && cmp(idx[i-1], pos) != 0 {
			rank = i + 1
		}
		r.Rows[pos].Rank = rank
		r.Rows[pos].RankKnown = true
		r.Rows[pos].Status = "RANKED"
	}
	r.Ranked = true
	r.Status = "COMPLETE_SYNTHETIC_UNIVERSE"
	return r, nil
}
