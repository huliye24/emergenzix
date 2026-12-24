package historical

import (
	"fmt"
	"math"
)

// CommonRandomResult holds statistical summary of paired simulations.
// All values are computed using unbiased sample formulas (division by n-1).
// VarDiff is the sample variance of the differences between candidate and baseline.
// VarCand, VarBase, and Cov are the sample variance of candidate, baseline, and
// the sample covariance between candidate and baseline respectively.
// MeanDiff is the mean of the differences.
// Difference is VarDiff minus the reference sum of VarCand and VarBase
// (theoretical zero covariance). Ratio divides VarDiff by the reference
// sum, and is undefined when both arms are constant.
// The function does not modify the input slices.
// It returns an error if len(cand) != len(base) or len < 2.
// The calculation uses float64 and is numerically stable.
//
// Example:
//   cand = []float64{1,2,3}
//   base = []float64{2,3,4}
//   result, _ := ComputeCommonRandomVariance(cand, base)
//   fmt.Println(result.VarDiff) // 0
//   fmt.Println(result.Ratio)   // 0
// The returned struct is intentionally simple; callers may compute
// further diagnostics such as confidence bounds, but that is outside the scope
// of this test‑driven implementation.

type CommonRandomResult struct {
	VarDiff    float64
	VarCand    float64
	VarBase    float64
	Cov        float64
	MeanDiff   float64
	Difference float64
	Ratio      float64
}

// ComputeCommonRandomVariance computes statistics for paired simulations.
// The slices must have the same length and contain at least two elements.
// It does not modify the arguments.
func ComputeCommonRandomVariance(cand, base []float64) (*CommonRandomResult, error) {
	if len(cand) != len(base) {
		return nil, fmt.Errorf("candidate and baseline slices have different lengths: %d vs %d", len(cand), len(base))
	}
	n := len(cand)
	if n > 1000000 || n < 2 {
		return nil, fmt.Errorf("at least two elements required; got %d", n)
	}

	// Compute means
	sumCand, sumBase, sumDiff := 0.0, 0.0, 0.0
	for i := 0; i < n; i++ {
		sumCand += cand[i] - cand[0]
		sumBase += base[i] - base[0]
		sumDiff += cand[i] - base[i]
	}
	meanCand := sumCand / float64(n)
	meanBase := sumBase / float64(n)
	meanDiff := sumDiff / float64(n)

	// Compute variances and covariance
	varCand, varBase, cov, varDiff := 0.0, 0.0, 0.0, 0.0
	for i := 0; i < n; i++ {
		dc := (cand[i] - cand[0]) - meanCand
		db := (base[i] - base[0]) - meanBase
		dd := (cand[i] - base[i]) - meanDiff
		varCand += dc * dc
		varBase += db * db
		cov += dc * db
		varDiff += dd * dd
	}
	denom := float64(n - 1)
	varCand /= denom
	varBase /= denom
	cov /= denom
	varDiff /= denom

	refSum := varCand + varBase
	difference := varDiff - refSum

	// Calculate ratio per test expectations
	for _, v := range []float64{varDiff, refSum, cov, meanDiff} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("invalid paired moment")
		}
	}
	ratio := math.NaN()
	if refSum > 0 {
		ratio = varDiff / refSum
	}
	return &CommonRandomResult{
		VarDiff:    varDiff,
		VarCand:    varCand,
		VarBase:    varBase,
		Cov:        cov,
		MeanDiff:   meanDiff,
		Difference: difference,
		Ratio:      ratio,
	}, nil
}

type CRNDesign struct{ World, Contract, DrawBudget string }
type CRNArm struct {
	Design CRNDesign
	IDs    []string
	Values []float64
}

// PairedCRN compares to a zero-covariance reference without simulating another arm.
func PairedCRN(expected []string, a, b CRNArm) (*CommonRandomResult, error) {
	d := a.Design
	n := len(expected)
	bad := fmt.Errorf("mismatched CRN design")
	if n > 1000000 || d != b.Design || d.World == "" || d.Contract == "" || d.DrawBudget == "" || len(a.Values) != n || len(b.Values) != n || len(a.IDs) != n || len(b.IDs) != n {
		return nil, bad
	}
	seen := map[string]bool{}
	for i, id := range expected {
		if seen[id] || id == "" || a.IDs[i] != id || b.IDs[i] != id {
			return nil, bad
		}
		seen[id] = true
	}
	return ComputeCommonRandomVariance(a.Values, b.Values)
}
