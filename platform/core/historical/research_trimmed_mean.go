package historical

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
)

const researchTrimMax = 65536

type TrimmedMeanResult struct {
	OriginalMean, TrimmedMean                               float64
	TrimmedCount, TrimOneSide, OriginalCount, RetainedCount int
	OriginalExact, TrimmedExact, Rounding                   string
	TrimPct                                                 float64
}

// Legacy binary64 fraction convention: floor of rounded fraction*n.
// Means computed from exact binary64 rationals, then rounded once for display.
func ComputeTrimmedMean(values []float64, trimPct float64) (TrimmedMeanResult, error) {
	if math.IsNaN(trimPct) || math.IsInf(trimPct, 0) || trimPct < 0 || trimPct >= 0.5 || len(values) == 0 || len(values) > researchTrimMax {
		return TrimmedMeanResult{}, fmt.Errorf("invalid trim fraction or sample size")
	}
	k := int(math.Floor(trimPct * float64(len(values))))
	return researchTrimCalculate(values, k, trimPct)
}
func researchTrimCalculate(values []float64, k int, fraction float64) (TrimmedMeanResult, error) {
	n := len(values)
	if n == 0 || n > researchTrimMax || k < 0 || k >= (n+1)/2 {
		return TrimmedMeanResult{}, fmt.Errorf("invalid trim count")
	}
	sorted := append([]float64(nil), values...)
	for _, v := range sorted {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return TrimmedMeanResult{}, fmt.Errorf("nonfinite value")
		}
	}
	sort.Float64s(sorted)
	orig, trim := new(big.Rat), new(big.Rat)
	for i, v := range sorted {
		r := new(big.Rat).SetFloat64(v)
		orig.Add(orig, r)
		if i >= k && i < n-k {
			trim.Add(trim, r)
		}
	}
	orig.Quo(orig, big.NewRat(int64(n), 1))
	trim.Quo(trim, big.NewRat(int64(n-2*k), 1))
	o, _ := orig.Float64()
	m, _ := trim.Float64()
	return TrimmedMeanResult{OriginalMean: o, TrimmedMean: m, TrimmedCount: 2 * k, TrimOneSide: k, OriginalCount: n, RetainedCount: n - 2*k, OriginalExact: orig.RatString(), TrimmedExact: trim.RatString(), Rounding: "EXACT_BINARY64_INPUT_RATIONAL_MEAN_DISPLAY_ROUNDED_ONCE", TrimPct: fraction}, nil
}

type ResearchTrimPlan struct {
	Scope, Dataset, Version, Unit    string
	FrozenAt, WindowStart, WindowEnd int64
	Expected                         int
	TrimBP                           []int
}
type ResearchTrimRow struct {
	TrimBP int
	Result TrimmedMeanResult
}
type ResearchTrimReport struct {
	Plan                        ResearchTrimPlan
	Expected, Observed, Missing int
	Status, Uncertainty         string
	Rows                        []ResearchTrimRow
	ActualVerified              bool
}
type ResearchTrimValue struct {
	Known bool
	Value float64
}

func researchTrimToken(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}

// Pre-registered integer basis-point proportions (each tail). Complete-case
// descriptive census with explicit missing denominator, no zero imputation.
// Empty observed sample cannot define either mean. No inferential error bound.
func AuditResearchTrimmedMean(p ResearchTrimPlan, values []ResearchTrimValue) (ResearchTrimReport, error) {
	bad := func() (ResearchTrimReport, error) {
		return ResearchTrimReport{}, fmt.Errorf("invalid frozen trimmed mean plan")
	}
	if p.Scope != "SYNTHETIC_OFFLINE" || !researchTrimToken(p.Dataset) || !researchTrimToken(p.Version) || !researchTrimToken(p.Unit) || p.FrozenAt < 0 || p.WindowStart <= p.FrozenAt || p.WindowEnd <= p.WindowStart || p.Expected < 1 || p.Expected > researchTrimMax || len(values) != p.Expected || len(p.TrimBP) < 1 || len(p.TrimBP) > 32 || len(p.TrimBP)*p.Expected > 1000000 {
		return bad()
	}
	prev := -1
	for _, b := range p.TrimBP {
		if b < 0 || b >= 5000 || b <= prev {
			return bad()
		}
		prev = b
	}
	r := ResearchTrimReport{Plan: p, Expected: p.Expected, Status: "UNKNOWN_EMPTY_OBSERVED", Uncertainty: "NO_INFERENTIAL_ERROR_ESTIMATE"}
	r.Plan.TrimBP = append([]int(nil), p.TrimBP...)
	data := make([]float64, 0, len(values))
	for _, v := range values {
		if math.IsNaN(v.Value) || math.IsInf(v.Value, 0) || (!v.Known && v.Value != 0) {
			return bad()
		}
		if !v.Known {
			r.Missing++
			continue
		}
		data = append(data, v.Value)
	}
	r.Observed = len(data)
	if r.Observed == 0 {
		return r, nil
	}
	r.Status = "DESCRIPTIVE_OBSERVED_CENSUS"
	for _, b := range p.TrimBP {
		k := b * len(data) / 10000
		m, e := researchTrimCalculate(data, k, float64(b)/10000)
		if e != nil {
			return bad()
		}
		r.Rows = append(r.Rows, ResearchTrimRow{b, m})
	}
	return r, nil
}
