package strategy

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
)

type T900x321Allocation = map[string]float64
type T900x321VolatilityC008Strategy struct{}

func c008Token(s string) bool   { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c008Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// Allocate preserves the original helper API but fails closed (empty map)
// if any frozen roster member is unavailable/invalid. Exact positive
// rational ratios avoid reciprocal overflow and deterministic sorted
// rounding toward zero prevents allocating more than the requested budget.
// If a positive allocation cannot be represented, return UNKNOWN, not partial.
func (T900x321VolatilityC008Strategy) Allocate(vol map[string]float64, totalRisk float64) T900x321Allocation {
	empty := func() T900x321Allocation { return make(T900x321Allocation) }
	if !c008Finite(totalRisk) || totalRisk <= 0 || len(vol) == 0 || len(vol) > 128 {
		return empty()
	}
	keys := make([]string, 0, len(vol))
	weights := map[string]*big.Rat{}
	sum := new(big.Rat)
	for s, v := range vol {
		if !c008Token(s) || !c008Finite(v) || v <= 0 {
			return empty()
		}
		keys = append(keys, s)
		w := new(big.Rat).Inv(new(big.Rat).SetFloat64(v))
		weights[s] = w
		sum.Add(sum, w)
	}
	sort.Strings(keys)
	budget := new(big.Rat).SetFloat64(totalRisk)
	out := empty()
	for _, s := range keys {
		exact := new(big.Rat).Mul(budget, weights[s])
		exact.Quo(exact, sum)
		f, _ := exact.Float64()
		if !c008Finite(f) || f <= 0 {
			return empty()
		}
		if new(big.Rat).SetFloat64(f).Cmp(exact) > 0 {
			f = math.Nextafter(f, 0)
		}
		if f <= 0 {
			return empty()
		}
		out[s] = f
	}
	return out
}

type C008Plan struct {
	Scope, Dataset, Version, Source, Venue, Split, EstimateUnit, ReturnUnit, TimeUnit   string
	FrozenAt, Cutoff, GrossPPM, MaxWeightPPM, TargetVolBP, FeeBP, SlippageBP, FundingBP int64
	Assets                                                                              []string
	Cases                                                                               []C008Case
}
type C008Case struct {
	ID                    string
	DecisionAt, OutcomeAt int64
}
type C008Input struct {
	CaseID, Dataset, Version, Venue, Split, Instrument                              string
	EstimateEnd, EstimateAvailableAt, VolBP, ReturnEnd, ReturnAvailableAt, ReturnBP int64
	EstimateKnown, ReturnKnown                                                      bool
}
type C008Row struct {
	CaseID, Status                        string
	BaselinePPM, ManagedPPM               []int64
	BaselineRiskScaled, ManagedRiskScaled int64 // sum(weight ppm * vol bp), not measured portfolio volatility
	BaselineNetScaled, ManagedNetScaled   int64 // ppm * return bp / 1e6, fixture arithmetic only
}
type C008Report struct {
	Expected, AllocationKnown, Compared, Unknown, InvalidOrMissingEstimate, MissingOutcome int
	Rows                                                                                   []C008Row
	TotalNetScaled, WorstNetScaled, DrawdownScaled                                         [2]int64
	Loss, Flat                                                                             [2]int
	CompleteEconomics                                                                      bool
	Economics                                                                              string
}

// C008Compare evaluates equal-weight baseline and capped inverse-volatility
// candidate on identical caller-frozen synthetic cohorts. The conservative
// linear bound sum(w_i * sigma_i) assumes worst correlation; the baseline is an
// uncontrolled fixed comparator, not a recommended position. Managed
// weights are additionally scaled to the target bound and rounded down,
// retaining remainder as cash. One missing/zero volatility excludes the
// full cohort rather than silently changing composition.
func C008Compare(p C008Plan, in []C008Input) (C008Report, error) {
	var z C008Report
	bad := func() (C008Report, error) { return z, fmt.Errorf("invalid C008 synthetic frozen protocol") }
	if p.Scope != "SYNTHETIC_ENGINEERING" || p.TimeUnit != "UTC_UNIX_MS" || p.EstimateUnit != "ANNUALIZED_VOL_BASIS_POINTS" || p.ReturnUnit != "RETURN_BASIS_POINTS" ||
		!c008Token(p.Dataset) || !c008Token(p.Version) || !c008Token(p.Source) || !c008Token(p.Venue) || !c008Token(p.Split) ||
		p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.GrossPPM <= 0 || p.GrossPPM > 1e6 || p.MaxWeightPPM <= 0 || p.MaxWeightPPM > p.GrossPPM ||
		p.TargetVolBP <= 0 || p.TargetVolBP > 1e6 || p.FeeBP < 0 || p.FeeBP > 10000 || p.SlippageBP < 0 || p.SlippageBP > 10000 || p.FundingBP < -10000 || p.FundingBP > 10000 ||
		len(p.Assets) == 0 || len(p.Assets) > 128 || len(p.Cases) == 0 || len(p.Cases) > 16384/len(p.Assets) || len(in) > len(p.Cases)*len(p.Assets) {
		return bad()
	}
	assets := map[string]int{}
	for i, a := range p.Assets {
		if !c008Token(a) || !strings.HasPrefix(a, "SYNTH-") || len(a) <= 6 {
			return bad()
		}
		if _, ok := assets[a]; ok {
			return bad()
		}
		assets[a] = i
	}
	roster := map[string]C008Case{}
	prev := p.FrozenAt
	for _, c := range p.Cases {
		if !c008Token(c.ID) || c.DecisionAt <= prev || c.OutcomeAt <= c.DecisionAt || c.OutcomeAt > p.Cutoff {
			return bad()
		}
		if _, ok := roster[c.ID]; ok {
			return bad()
		}
		roster[c.ID] = c
		prev = c.OutcomeAt
	}
	type key struct{ c, a string }
	by := map[key]C008Input{}
	for _, x := range in {
		if !c008Token(x.CaseID) || !c008Token(x.Instrument) {
			return bad()
		}
		c, ok := roster[x.CaseID]
		if !ok {
			return bad()
		}
		if _, ok := assets[x.Instrument]; !ok {
			return bad()
		}
		if x.Dataset != p.Dataset || x.Version != p.Version || x.Venue != p.Venue || x.Split != p.Split {
			return bad()
		}
		k := key{x.CaseID, x.Instrument}
		if _, ok := by[k]; ok {
			return bad()
		}
		if x.EstimateKnown {
			if x.EstimateEnd <= p.FrozenAt || x.EstimateEnd >= c.DecisionAt || x.EstimateAvailableAt < x.EstimateEnd {
				return bad()
			}
			if x.EstimateAvailableAt <= c.DecisionAt && (x.VolBP < 0 || x.VolBP > 1e6) {
				return bad()
			}
		} else if x.EstimateEnd != 0 || x.EstimateAvailableAt != 0 || x.VolBP != 0 {
			return bad()
		}
		if x.ReturnKnown {
			if x.ReturnEnd != c.OutcomeAt || x.ReturnAvailableAt < x.ReturnEnd {
				return bad()
			}
			if x.ReturnAvailableAt <= p.Cutoff && (x.ReturnBP < -10000 || x.ReturnBP > 1e6) {
				return bad()
			}
		} else if x.ReturnEnd != 0 || x.ReturnAvailableAt != 0 || x.ReturnBP != 0 {
			return bad()
		}
		by[k] = x
	}
	r := C008Report{Expected: len(p.Cases), Economics: "SYNTHETIC_ALLOCATED_RETURN_NOT_ACTUAL_MARKET_OR_FILLS"}
	var peaks [2]int64
	for _, c := range p.Cases {
		row := C008Row{CaseID: c.ID, Status: "UNKNOWN"}
		v := make([]int64, len(p.Assets))
		ret := make([]int64, len(p.Assets))
		estOK, outOK := true, true
		for i, a := range p.Assets {
			x, ok := by[key{c.ID, a}]
			if !ok || !x.EstimateKnown || x.EstimateAvailableAt > c.DecisionAt || x.VolBP == 0 {
				estOK = false
			} else {
				v[i] = x.VolBP
			}
			if !ok || !x.ReturnKnown || x.ReturnAvailableAt > p.Cutoff {
				outOK = false
			} else {
				ret[i] = x.ReturnBP
			}
		}
		if !estOK {
			r.InvalidOrMissingEstimate++
		}
		if !outOK {
			r.MissingOutcome++
		}
		if !estOK {
			r.Unknown++
			r.Rows = append(r.Rows, row)
			continue
		}
		r.AllocationKnown++
		row.Status = "SYNTHETIC_ALLOCATION_OUTCOME_UNKNOWN"
		row.BaselinePPM = make([]int64, len(v))
		row.ManagedPPM = make([]int64, len(v))
		sum := new(big.Rat)
		inverse := make([]*big.Rat, len(v))
		for i, s := range v {
			inverse[i] = big.NewRat(1, s)
			sum.Add(sum, inverse[i])
		}
		equal := p.GrossPPM / int64(len(v))
		if equal > p.MaxWeightPPM {
			equal = p.MaxWeightPPM
		}
		for i, s := range v {
			row.BaselinePPM[i] = equal
			row.BaselineRiskScaled += equal * s
			exact := new(big.Rat).Mul(inverse[i], big.NewRat(p.GrossPPM, 1))
			exact.Quo(exact, sum)
			q := new(big.Int).Quo(exact.Num(), exact.Denom()).Int64()
			if q > p.MaxWeightPPM {
				q = p.MaxWeightPPM
			}
			row.ManagedPPM[i] = q
			row.ManagedRiskScaled += q * s
		}
		capRisk := p.TargetVolBP * 1000000
		if row.ManagedRiskScaled > capRisk {
			orig := row.ManagedRiskScaled
			row.ManagedRiskScaled = 0
			for i, q := range row.ManagedPPM {
				scaled := new(big.Int).Mul(big.NewInt(q), big.NewInt(capRisk))
				scaled.Quo(scaled, big.NewInt(orig))
				w := scaled.Int64()
				row.ManagedPPM[i] = w
				row.ManagedRiskScaled += w * v[i]
			}
		}
		if !outOK {
			r.Unknown++
			r.Rows = append(r.Rows, row)
			continue
		}
		row.Status = "SYNTHETIC_PAIRED"
		var gross [2]int64
		for i, s := range ret {
			net := s - p.FeeBP - p.SlippageBP - p.FundingBP
			row.BaselineNetScaled += row.BaselinePPM[i] * net
			row.ManagedNetScaled += row.ManagedPPM[i] * net
			gross[0] += row.BaselinePPM[i]
			gross[1] += row.ManagedPPM[i]
		}
		r.Compared++
		for i, n := range [2]int64{row.BaselineNetScaled, row.ManagedNetScaled} {
			if gross[i] == 0 {
				r.Flat[i]++
			}
			if n < 0 {
				r.Loss[i]++
			}
			r.TotalNetScaled[i] += n
			if r.Compared == 1 || n < r.WorstNetScaled[i] {
				r.WorstNetScaled[i] = n
			}
			if r.TotalNetScaled[i] > peaks[i] {
				peaks[i] = r.TotalNetScaled[i]
			}
			if dd := peaks[i] - r.TotalNetScaled[i]; dd > r.DrawdownScaled[i] {
				r.DrawdownScaled[i] = dd
			}
		}
		r.Rows = append(r.Rows, row)
	}
	r.CompleteEconomics = r.Unknown == 0 && r.Compared > 0
	return r, nil
}
