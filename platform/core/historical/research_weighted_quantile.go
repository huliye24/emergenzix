package historical

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ResearchWeightedQuantileMaxPoints bounds the offline input and sorting work.
const ResearchWeightedQuantileMaxPoints = 100000

const (
	ResearchWeightedQuantileOK       = "OK"
	ResearchWeightedQuantileInvalid  = "INVALID"
	ResearchWeightedQuantileEmpty    = "UNDEFINED_EMPTY"
	ResearchWeightedQuantileZeroMass = "UNDEFINED_ZERO_MASS"
)

// WeightedPoint is a value and its nonnegative empirical mass. All Values
// must share one caller-declared unit and all Weights one comparable weight
// unit. Weight need not be normalized; zero mass is excluded from the CDF.
type WeightedPoint struct{ Value, Weight float64 }

// ResearchWeightedQuantileResult is a descriptive, offline result. ExpectedCount
// is the input denominator; PositiveWeightCount is the effective support-row
// denominator, excluding ZeroWeightCount. TotalWeightExact is the exact mass
// denominator and TargetMassExact is q times that mass, in the declared weight
// unit. Both strings are exact rational binary64 values, possibly exceeding
// float64's range. No missing/invalid row is dropped. Value is meaningful only
// if Status==OK, in ValueUnit, without interpolation or rounding beyond the
// supplied binary64 support (both signs of zero are canonicalized to +0).
// Unknown mass strings are empty only for invalid input.
type ResearchWeightedQuantileResult struct {
	Status                                              string
	Value, Quantile                                     float64
	ValueUnit, WeightUnit                               string
	ExpectedCount, PositiveWeightCount, ZeroWeightCount int
	TotalWeightExact, TargetMassExact                   string
}

func researchWeightedQuantileUnit(s string) bool {
	return len(s) > 0 && len(s) <= 128 && utf8.ValidString(s) &&
		strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func researchWeightedQuantileFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// ResearchWeightedQuantile computes the left inverse of the caller-supplied
// weighted empirical CDF. For 0<q<=1 the result is the smallest positive-mass
// support value whose cumulative mass is >=q*total mass. At q=0 it is the
// smallest positive-mass support value (zero-weight extrema never count).
// All finite binary64 weights and q are interpreted exactly as binary rationals;
// no epsilon, floating summation, interpolation, or decimal reinterpretation
// is used. Sorting a private positive-mass slice gives O(n log n) comparisons;
// n is bounded and rational bit sizes are bounded by finite binary64 inputs.
// Units are declared labels only; the caller must ensure comparability.
// This is not an inferential interval, trading rule or evidence of profitability.
func ResearchWeightedQuantile(v []WeightedPoint, q float64, valueUnit, weightUnit string) (ResearchWeightedQuantileResult, error) {
	r := ResearchWeightedQuantileResult{Status: ResearchWeightedQuantileInvalid, ExpectedCount: len(v)}
	if !researchWeightedQuantileUnit(valueUnit) || !researchWeightedQuantileUnit(weightUnit) {
		return r, fmt.Errorf("invalid value or weight unit")
	}
	r.ValueUnit, r.WeightUnit = valueUnit, weightUnit
	if len(v) > ResearchWeightedQuantileMaxPoints || !researchWeightedQuantileFinite(q) || q < 0 || q > 1 {
		return r, fmt.Errorf("invalid quantile or point budget")
	}
	if q == 0 {
		q = 0
	} // canonicalize -0.
	r.Quantile = q
	a := make([]WeightedPoint, 0, len(v))
	var total, w big.Rat
	for i, x := range v {
		// Even zero-weight rows must be valid: missing or invalid observations
		// cannot bypass validation by assigning mass zero.
		if x.Weight < 0 || !researchWeightedQuantileFinite(x.Value) || w.SetFloat64(x.Weight) == nil {
			return r, fmt.Errorf("invalid weighted point at index %d", i)
		}
		if x.Weight == 0 {
			continue
		}
		if x.Value == 0 {
			x.Value = 0
		} // canonical zero removes tie-order dependence.
		a = append(a, x)
		total.Add(&total, &w)
	}
	r.PositiveWeightCount = len(a)
	r.ZeroWeightCount = len(v) - len(a)
	r.TotalWeightExact = total.RatString()
	var target, remaining big.Rat
	target.Mul(&total, w.SetFloat64(q))
	r.TargetMassExact = target.RatString()
	if len(v) == 0 {
		r.Status = ResearchWeightedQuantileEmpty
		return r, nil
	}
	if total.Sign() == 0 {
		r.Status = ResearchWeightedQuantileZeroMass
		return r, nil
	}
	sort.Slice(a, func(i, j int) bool { return a[i].Value < a[j].Value })
	remaining.Set(&target)
	for _, x := range a {
		remaining.Sub(&remaining, w.SetFloat64(x.Weight))
		if remaining.Sign() <= 0 {
			r.Value, r.Status = x.Value, ResearchWeightedQuantileOK
			return r, nil
		}
	}
	// Exact arithmetic makes this unreachable for valid positive mass and q.
	// Fail closed instead of inventing a quantile if the invariant is broken.
	r.Status = ResearchWeightedQuantileInvalid
	return r, fmt.Errorf("weighted quantile invariant failed")
}

// WeightedQuantile preserves the earlier convenience API. The richer report
// is the research entry point when caller-declared units and denominators are
// required. Undefined or invalid data returns (0,false), never an estimate.
func WeightedQuantile(v []WeightedPoint, q float64) (float64, bool) {
	r, err := ResearchWeightedQuantile(v, q, "caller-value-unit", "caller-weight-unit")
	return r.Value, err == nil && r.Status == ResearchWeightedQuantileOK
}
