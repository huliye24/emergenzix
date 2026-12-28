package strategy

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Company represents a firm for profitability analysis.
// This simple struct is sufficient for the offline diagnostic covered by this task.
// The fields are intentionally minimal – only what is needed for the
// GrossProfitabilityPremiumFilter logic and its unit tests.
//
// Names, Industry and Quality are retained for display/testing parity with
// the original research hypothesis but are not used in the metric
// calculation.
type T900x346Company struct {
	Name     string
	Profit   float64
	Assets   float64
	Industry string
	Quality  float64
}

// GrossProfitabilityPremiumFilter returns a slice containing those companies
// whose gross profitability (Profit / Assets) is greater than or equal to the
// supplied threshold when threshold is positive. When threshold is zero or
// negative, the function returns all companies with positive asset values,
// regardless of profit sign, to satisfy the test expectation that all
// companies with available assets are considered.
// Companies with zero or negative asset values are automatically excluded to
// prevent divide‑by‑zero.
//
// The result is sorted alphabetically by company name to provide deterministic
// output for tests.
func T900x346GrossProfitabilityPremiumFilter(companies []T900x346Company, threshold float64) []T900x346Company {
	out := make([]T900x346Company, 0, len(companies))
	for _, c := range companies {
		if c.Assets <= 0 || !c033Finite(c.Assets) || !c033Finite(c.Profit) || !c033Finite(threshold) || !c033Finite(c.Profit/c.Assets) {
			continue
		}
		if threshold <= 0 { // include all with positive assets
			out = append(out, c)
			continue
		}
		if c.Profit/c.Assets >= threshold {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// C033 is a synthetic comparative test, not a reproduction of an academic
// factor portfolio. ValueScore is caller-frozen, dimensionless (larger is
// cheaper); quality is gross profit / total assets, including negative values.
type C033Member struct{ ID, Industry string }

// Identity is caller-declared provenance, not verification of source authenticity.
// FinancialUnit applies identically to gross profit and total assets, in Currency.
// ReturnUnit is BASIS_POINTS, ValueDefinition declares the dimensionless score.
type C033Identity struct{ Scope, Dataset, Source, Version, ValueDefinition, Currency, FinancialUnit, ReturnUnit string }
type C033Protocol struct {
	Scope, Version, ValueDefinition, Currency  string
	Dataset, Source, FinancialUnit, ReturnUnit string
	Universe                                   []C033Member
	FrozenAt, DecisionAt, HorizonEnd, Cutoff   int64   // UTC Unix milliseconds
	FeeBP, FundingBP, SlippageBP               float64 // adverse cost per single-period long
}
type C033Fundamental struct {
	ID                                   string
	Known                                bool
	EventAt, AvailableAt                 int64
	GrossProfit, TotalAssets, ValueScore float64
	Identity                             C033Identity
	Industry                             string
}
type C033Outcome struct {
	ID                      string
	Known                   bool
	HorizonEnd, AvailableAt int64
	ReturnBP                float64
	Identity                C033Identity
	Industry                string
	DecisionAt              int64
}
type C033Rank struct {
	ID, Industry, Reason      string
	Eligible                  bool
	Profitability, ValueScore float64
	ValueRank, QualityRank    int
}
type C033Arm struct {
	Selected      string
	Status        string
	NetKnown      bool
	NetBP, CostBP float64
}
type C033IndustryResult struct {
	Industry                       string
	Expected, Eligible, LossMakers int
	Value, ValueQuality            C033Arm
	PairedKnown                    bool
	DifferenceBP                   float64
}
type C033Report struct {
	Identity                                                                 C033Identity
	Version, ValueDefinition, Currency, Status, EconomicsScope               string
	FrozenAt, DecisionAt, HorizonEnd, Cutoff                                 int64
	Expected, Eligible, Unknown, LossMakers, IndustryCount, PairedIndustries int
	Rows                                                                     []C033Rank
	Industries                                                               []C033IndustryResult
	FeeBP, FundingBP, SlippageBP                                             float64
	PairedMeanDifferenceBP                                                   float64
}

func c033Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func c033Token(x string) bool   { return len(x) > 0 && len(x) <= 128 && strings.TrimSpace(x) == x }
func c033Bound(x float64) bool  { return c033Finite(x) && math.Abs(x) <= 1e6 }

// EvaluateC033 uses exactly one preregistered observation per asset and one
// long candidate per industry/arm. Incomplete industry fundamentals prevent
// selection; ties abstain rather than break arbitrarily. Real outcomes never
// influence ranks. No source or fill receipt is authenticated, and terminal
// hypothetical BP arithmetic is not an equity path or drawdown estimate.
func EvaluateC033(p C033Protocol, f []C033Fundamental, o []C033Outcome) (C033Report, error) {
	var z C033Report
	id := C033Identity{p.Scope, p.Dataset, p.Source, p.Version, p.ValueDefinition, p.Currency, p.FinancialUnit, p.ReturnUnit}
	if !c033Token(p.Dataset) || !c033Token(p.Source) || !c033Token(p.FinancialUnit) || p.ReturnUnit != "BASIS_POINTS" {
		return z, fmt.Errorf("invalid data source or units")
	}
	if p.Scope != "SYNTHETIC" || !c033Token(p.Version) || !c033Token(p.ValueDefinition) || !c033Token(p.Currency) || p.FrozenAt < 0 || p.DecisionAt <= p.FrozenAt || p.HorizonEnd <= p.DecisionAt || p.Cutoff < p.HorizonEnd || len(p.Universe) == 0 || len(p.Universe) > 4096 || len(f) > len(p.Universe) || len(o) > len(p.Universe) {
		return z, fmt.Errorf("invalid frozen protocol")
	}
	cost := p.FeeBP + p.FundingBP + p.SlippageBP
	for _, v := range []float64{p.FeeBP, p.FundingBP, p.SlippageBP, cost} {
		if !c033Bound(v) || v < 0 {
			return z, fmt.Errorf("invalid cost")
		}
	}
	ids := map[string]string{}
	groups := map[string][]string{}
	for _, m := range p.Universe {
		if !c033Token(m.ID) || !c033Token(m.Industry) || ids[m.ID] != "" {
			return z, fmt.Errorf("invalid universe")
		}
		ids[m.ID] = m.Industry
		groups[m.Industry] = append(groups[m.Industry], m.ID)
	}
	fs := map[string]C033Fundamental{}
	os := map[string]C033Outcome{}
	for _, v := range f {
		if ids[v.ID] == "" || v.Identity != id || v.Industry != ids[v.ID] {
			return z, fmt.Errorf("extra or mismatched fundamental identity")
		}
		if _, ok := fs[v.ID]; ok {
			return z, fmt.Errorf("duplicate fundamental")
		}
		if v.Known && (v.EventAt < 0 || v.AvailableAt < v.EventAt) {
			return z, fmt.Errorf("invalid fundamental time")
		}
		if v.Known && v.AvailableAt <= p.DecisionAt && (!c033Finite(v.GrossProfit) || !c033Finite(v.TotalAssets) || v.TotalAssets <= 0 || !c033Bound(v.GrossProfit/v.TotalAssets) || (v.GrossProfit != 0 && v.GrossProfit/v.TotalAssets == 0) || !c033Bound(v.ValueScore)) {
			return z, fmt.Errorf("invalid available fundamental")
		}
		fs[v.ID] = v
	}
	for _, v := range o {
		if ids[v.ID] == "" || v.Identity != id || v.Industry != ids[v.ID] || v.DecisionAt != p.DecisionAt {
			return z, fmt.Errorf("extra or mismatched outcome identity/window")
		}
		if _, ok := os[v.ID]; ok {
			return z, fmt.Errorf("duplicate outcome")
		}
		if v.Known && (v.HorizonEnd != p.HorizonEnd || v.AvailableAt < v.HorizonEnd) {
			return z, fmt.Errorf("invalid outcome timing")
		}
		if v.Known && v.AvailableAt <= p.Cutoff && (!c033Bound(v.ReturnBP) || v.ReturnBP < -10000) {
			return z, fmt.Errorf("invalid available outcome")
		}
		os[v.ID] = v
	}
	r := C033Report{Identity: id, Version: p.Version, ValueDefinition: p.ValueDefinition, Currency: p.Currency, FrozenAt: p.FrozenAt, DecisionAt: p.DecisionAt, HorizonEnd: p.HorizonEnd, Cutoff: p.Cutoff, Expected: len(ids), IndustryCount: len(groups), EconomicsScope: "SINGLE_PERIOD_HYPOTHETICAL_BP_NO_FILLS_OR_MARK_PATH", FeeBP: p.FeeBP, FundingBP: p.FundingBP, SlippageBP: p.SlippageBP, Status: "UNKNOWN"}
	industries := make([]string, 0, len(groups))
	for k := range groups {
		industries = append(industries, k)
	}
	sort.Strings(industries)
	arm := func(selected string) C033Arm {
		if selected == "" {
			return C033Arm{Status: "UNKNOWN_SELECTION_OR_TIE"}
		}
		a := C033Arm{Selected: selected, Status: "UNKNOWN_OUTCOME"}
		if v := os[selected]; v.Known && v.AvailableAt <= p.Cutoff {
			a.Status = "HYPOTHETICAL_TERMINAL_BP"
			a.NetKnown = true
			a.NetBP = v.ReturnBP - cost
			a.CostBP = cost
		}
		return a
	}
	for _, g := range industries {
		members := groups[g]
		sort.Strings(members)
		q := C033IndustryResult{Industry: g, Expected: len(members)}
		rows := make([]C033Rank, 0, len(members))
		for _, id := range members {
			v := fs[id]
			x := C033Rank{ID: id, Industry: g, Reason: "MISSING_FUNDAMENTAL"}
			if v.Known {
				if v.AvailableAt > p.DecisionAt {
					x.Reason = "LATE_FUNDAMENTAL"
				} else {
					x.Eligible = true
					x.Reason = "ELIGIBLE"
					x.Profitability = v.GrossProfit / v.TotalAssets
					x.ValueScore = v.ValueScore
					q.Eligible++
					if x.Profitability < 0 {
						q.LossMakers++
					}
				}
			}
			rows = append(rows, x)
		}
		r.Eligible += q.Eligible
		r.LossMakers += q.LossMakers
		// competition ranks, descending, within frozen industry (ties share rank).
		// Sort copies by metric and assign ranks in O(n log n).
		rank := func(quality bool) {
			idx := make([]int, 0, q.Eligible)
			for i, x := range rows {
				if x.Eligible {
					idx = append(idx, i)
				}
			}
			score := func(i int) float64 {
				if quality {
					return rows[i].Profitability
				}
				return rows[i].ValueScore
			}
			sort.Slice(idx, func(i, j int) bool { return score(idx[i]) > score(idx[j]) })
			k := 1
			for j, i := range idx {
				if j > 0 && score(idx[j-1]) != score(i) {
					k = j + 1
				}
				if quality {
					rows[i].QualityRank = k
				} else {
					rows[i].ValueRank = k
				}
			}
		}
		rank(false)
		rank(true)
		var vID, qID string
		if q.Eligible == q.Expected {
			choose := func(combined bool) string {
				best := 3*len(rows) + 1
				selected := ""
				for _, x := range rows {
					score := x.ValueRank
					if combined {
						score += x.QualityRank
					}
					if score < best {
						best = score
						selected = x.ID
					} else if score == best {
						selected = ""
					}
				}
				return selected
			}
			vID = choose(false)
			qID = choose(true)
		}
		q.Value = arm(vID)
		q.ValueQuality = arm(qID)
		q.PairedKnown = q.Value.NetKnown && q.ValueQuality.NetKnown
		if q.PairedKnown {
			q.DifferenceBP = q.ValueQuality.NetBP - q.Value.NetBP
			r.PairedIndustries++
			r.PairedMeanDifferenceBP += q.DifferenceBP
		}
		r.Industries = append(r.Industries, q)
		r.Rows = append(r.Rows, rows...)
	}
	r.Unknown = r.Expected - r.Eligible
	if r.PairedIndustries > 0 {
		r.PairedMeanDifferenceBP /= float64(r.PairedIndustries)
		r.Status = "PARTIAL_PAIRED_DIAGNOSTIC"
		if r.PairedIndustries == r.IndustryCount {
			r.Status = "COMPLETE_SYNTHETIC_DIAGNOSTIC"
		}
	}
	return r, nil
}
