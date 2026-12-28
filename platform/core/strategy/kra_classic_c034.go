package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

type T900x347C034Asset struct {
	ID                               string
	Size, Quality, Liquidity, Return float64
	Tradable                         bool
}
type T900x347C034Result struct {
	N, SmallN, LargeN                                     int
	Uncontrolled, QualityControlled, Costs, NetControlled float64
	Status                                                string
	QualityCounts                                         [4]int
}

func c034Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// Legacy untimed close-return diagnostic. Freeze group membership once;
// quality control averages two within-size/quality strata over the same
// universe. Unpopulated strata are insufficient, never silently re-ranked.
func T900x347C034SizeFactor(assets []T900x347C034Asset, minLiquidity, feeBps float64) (T900x347C034Result, error) {
	r := T900x347C034Result{Status: "UNKNOWN"}
	bad := func() (T900x347C034Result, error) {
		return T900x347C034Result{}, errors.New("invalid C034 legacy inputs")
	}
	if len(assets) == 0 || len(assets) > 100000 || minLiquidity < 0 || feeBps < 0 || feeBps > 10000 || !c034Finite(minLiquidity) || !c034Finite(feeBps) {
		return bad()
	}
	seen := map[string]bool{}
	var v []T900x347C034Asset
	for _, a := range assets {
		if !c034ID(a.ID) || seen[a.ID] || !c034Finite(a.Size) || a.Size <= 0 || !c034Finite(a.Quality) || !c034Finite(a.Liquidity) || a.Liquidity < 0 || !c034Finite(a.Return) {
			return bad()
		}
		seen[a.ID] = true
		if a.Tradable && a.Liquidity > 0 && a.Liquidity >= minLiquidity {
			v = append(v, a)
		}
	}
	r.N = len(v)
	if len(v) < 2 {
		return r, nil
	}
	sort.Slice(v, func(i, j int) bool { return v[i].Size < v[j].Size || v[i].Size == v[j].Size && v[i].ID < v[j].ID })
	h := len(v) / 2
	if v[h-1].Size == v[h].Size {
		return r, nil
	}
	r.SmallN = h
	r.LargeN = len(v) - h
	var s [4]float64
	var raw [2]float64
	for i, a := range v {
		g := 0
		if i >= h {
			g = 1
		}
		q := 0
		if a.Quality >= .5 {
			q = 1
		}
		raw[g] += a.Return / float64([]int{r.SmallN, r.LargeN}[g])
		r.QualityCounts[g*2+q]++
	}
	r.Uncontrolled = raw[0] - raw[1]
	if !c034Finite(r.Uncontrolled) {
		return bad()
	}
	for _, n := range r.QualityCounts {
		if n == 0 {
			r.Status = "INSUFFICIENT_QUALITY"
			return r, nil
		}
	}
	for i, a := range v {
		g := 0
		if i >= h {
			g = 1
		}
		if a.Quality >= .5 {
			g = g*2 + 1
		} else {
			g *= 2
		}
		s[g] += a.Return / float64(r.QualityCounts[g])
	}
	r.QualityControlled = (s[0]-s[2])/2 + (s[1]-s[3])/2
	r.Costs = feeBps / 10000
	r.NetControlled = r.QualityControlled - r.Costs
	if !c034Finite(r.QualityControlled) || !c034Finite(r.NetControlled) {
		return bad()
	}
	r.Status = "OK"
	return r, nil
}

const C034MaxAssets = 4096

type C034ID struct{ Scope, Dataset, Version, Source, Venue, SizeUnit, QualityUnit, LiquidityUnit, ReturnUnit, TimeUnit string }
type C034Asset struct {
	ID                                                 string
	FeatureAt, AvailableAt, Size, QualityBP, Liquidity int64
	Known, Tradable                                    bool
}
type C034Plan struct {
	Identity                                                                        C034ID
	FrozenAt, OOSStart, OOSEnd, Cutoff, SizeCut, QualityCutBP, MinLiquidity, CostBP int64
	Assets                                                                          []C034Asset
}
type C034Outcome struct {
	Identity                        C034ID
	Asset, PlanSHA                  string
	From, To, AvailableAt, ReturnBP int64
	Known                           bool
}
type C034Report struct {
	Identity                                                        C034ID
	PlanSHA                                                         string
	Cutoff                                                          int64
	Expected, Eligible, Ineligible, UnknownFeatures, Known, Missing int
	ExpectedCells, KnownCells                                       [4]int
	Status, RawBP, ControlledBP, RawNetBP, ControlledNetBP          string
	TradingPermitted                                                bool
}

func c034ID(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}

// Full fixed caller plan digest; cutoff excluded so one roster is replayable.
func C034PlanSHA(p C034Plan) string {
	id := p.Identity
	if id.Scope != "SYNTHETIC_ENGINEERING" || id.SizeUnit != "CAPITAL_TICKS" || id.QualityUnit != "BASIS_POINTS" || id.LiquidityUnit != "BASE_LOTS" || id.ReturnUnit != "BASIS_POINTS" || id.TimeUnit != "UTC_UNIX_MS" || !c034ID(id.Dataset) || !c034ID(id.Version) || !c034ID(id.Source) || !c034ID(id.Venue) || p.FrozenAt <= 0 || p.OOSStart <= p.FrozenAt || p.OOSEnd <= p.OOSStart || p.Cutoff < p.FrozenAt || p.SizeCut <= 0 || p.SizeCut > 1e12 || p.QualityCutBP < 0 || p.QualityCutBP > 10000 || p.MinLiquidity < 1 || p.MinLiquidity > 1e12 || p.CostBP < 0 || p.CostBP > 10000 || len(p.Assets) < 1 || len(p.Assets) > C034MaxAssets {
		return ""
	}
	seen := map[string]bool{}
	for _, a := range p.Assets {
		if !c034ID(a.ID) || seen[a.ID] {
			return ""
		}
		seen[a.ID] = true
		if !a.Known {
			if a.FeatureAt != 0 || a.AvailableAt != 0 || a.Size != 0 || a.QualityBP != 0 || a.Liquidity != 0 || a.Tradable {
				return ""
			}
			continue
		}
		if a.FeatureAt <= 0 || a.AvailableAt < a.FeatureAt || a.AvailableAt > p.FrozenAt || a.Size <= 0 || a.Size > 1e12 || a.QualityBP < 0 || a.QualityBP > 10000 || a.Liquidity < 0 || a.Liquidity > 1e12 {
			return ""
		}
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("C034-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// C034Audit compares raw spread with equally weighted within-quality-stratum
// spreads using the SAME predeclared size groups and complete eligible OOS
// cohort. Cost is a caller-declared common aggregate BP proxy (no fills).
func C034Audit(p C034Plan, rows []C034Outcome) (C034Report, error) {
	var z C034Report
	bad := func() (C034Report, error) { return z, fmt.Errorf("invalid C034 frozen synthetic evidence") }
	sha := C034PlanSHA(p)
	if sha == "" || len(rows) > 2*C034MaxAssets {
		return bad()
	}
	r := C034Report{Identity: p.Identity, PlanSHA: sha, Cutoff: p.Cutoff, Expected: len(p.Assets), Status: "HOLD_UNKNOWN_OR_INSUFFICIENT"}
	roster := map[string]bool{}
	cells := map[string]int{}
	for _, a := range p.Assets {
		roster[a.ID] = true
		if !a.Known {
			r.UnknownFeatures++
			continue
		}
		if !a.Tradable || a.Liquidity < p.MinLiquidity {
			r.Ineligible++
			continue
		}
		g := 0
		if a.Size >= p.SizeCut {
			g = 2
		}
		if a.QualityBP >= p.QualityCutBP {
			g++
		}
		cells[a.ID] = g
		r.ExpectedCells[g]++
		r.Eligible++
	}
	by := map[string]C034Outcome{}
	for _, x := range rows {
		if x.AvailableAt > p.Cutoff {
			continue
		}
		if !c034ID(x.Asset) || !roster[x.Asset] || x.Identity != p.Identity || x.PlanSHA != sha || x.From != p.OOSStart || x.To != p.OOSEnd {
			return bad()
		}
		if _, ok := by[x.Asset]; ok {
			return bad()
		}
		if !x.Known {
			if x.AvailableAt != 0 || x.ReturnBP != 0 {
				return bad()
			}
		} else if x.AvailableAt < x.To || x.ReturnBP < -10000 || x.ReturnBP > 1000000 {
			return bad()
		}
		by[x.Asset] = x
	}
	var sums [4]int64
	if p.Cutoff < p.OOSEnd {
		r.Status = "HOLD_OUTCOME_NOT_DUE"
		return r, nil
	}
	for a, g := range cells {
		x, ok := by[a]
		if !ok || !x.Known {
			r.Missing++
			continue
		}
		r.Known++
		r.KnownCells[g]++
		sums[g] += x.ReturnBP
	}
	if r.UnknownFeatures > 0 || r.Missing > 0 {
		return r, nil
	}
	n := r.ExpectedCells
	if n[0]+n[1] == 0 || n[2]+n[3] == 0 {
		return r, nil
	}
	raw := new(big.Rat).Sub(big.NewRat(sums[0]+sums[1], int64(n[0]+n[1])), big.NewRat(sums[2]+sums[3], int64(n[2]+n[3])))
	r.RawBP = raw.RatString()
	r.RawNetBP = new(big.Rat).Sub(raw, big.NewRat(p.CostBP, 1)).RatString()
	for _, v := range n {
		if v == 0 {
			r.Status = "HOLD_EMPTY_QUALITY_STRATUM"
			return r, nil
		}
	}
	low := new(big.Rat).Sub(big.NewRat(sums[0], int64(n[0])), big.NewRat(sums[2], int64(n[2])))
	high := new(big.Rat).Sub(big.NewRat(sums[1], int64(n[1])), big.NewRat(sums[3], int64(n[3])))
	controlled := new(big.Rat).Quo(new(big.Rat).Add(low, high), big.NewRat(2, 1))
	r.ControlledBP = controlled.RatString()
	r.ControlledNetBP = new(big.Rat).Sub(controlled, big.NewRat(p.CostBP, 1)).RatString()
	r.Status = "COMPLETE_SYNTHETIC_STRATIFIED_SPREAD_ONLY"
	return r, nil
}
