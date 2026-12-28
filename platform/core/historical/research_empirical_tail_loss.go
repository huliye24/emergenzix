package historical

import (
	"errors"
	"math"
	"sort"
)

// Result contains computed VaR, Expected Shortfall (ES) and related metrics.
// N is the number of loss samples, Alpha is the confidence level.
// TailMass is the effective tail mass n*(1-Alpha).
// VaR is the empirical nearest-rank quantile (ceil(alpha*n)).
// ES is the average loss in the worst tailMass mass, including fractional boundary.
// The computation follows Rockafellar & Uryasev (2002) for empirical data.
// An empty or invalid input returns an error.
//
// The losses array is not modified.
//
// Errors: returns error if losses is empty, contains non-finite values, or if alpha not in (0,1).
func T900x165EmpiricalTailLoss(losses []float64, alpha float64) (T900x165Result, error) {
	n := len(losses)
	if n == 0 {
		return T900x165Result{}, errors.New("losses slice is empty")
	}
	if !(alpha > 0 && alpha < 1) {
		return T900x165Result{}, errors.New("alpha must be in (0,1)")
	}
	// Validate finiteness.
	for _, v := range losses {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return T900x165Result{}, errors.New("losses contain non-finite values")
		}
	}

	// Make a copy and sort ascending.
	sorted := make([]float64, n)
	copy(sorted, losses)
	sort.Float64s(sorted)

	rank := int(math.Ceil(alpha * float64(n))) // 1-based
	if rank < 1 {
		rank = 1
	}
	if rank > n {
		rank = n
	}
	var varLoss float64 = sorted[rank-1]

	// Tail mass.
	tailMass := float64(n) * (1 - alpha)
	// Count of full observations strictly worse than VaR.
	m := n - rank // number of observations with loss > VaR
	// Fractional part.
	frac := tailMass - float64(m)
	if frac < 0 {
		// should not happen due to math rounding; clamp
		frac = 0
	}

	// Sum of worst full observations.
	var sumFull float64
	if m > 0 {
		for i := rank; i < n; i++ { // indices > rank-1
			sumFull += sorted[i]
		}
	}
	// Add fractional part of VaR.
	tailSum := sumFull + frac*varLoss
	es := tailSum / tailMass

	return T900x165Result{N: n, Alpha: alpha, VaR: varLoss, ES: es, TailMass: tailMass}, nil
}

// Result represents the outcome of EmpiricalTailLoss.
type T900x165Result struct {
	N        int
	Alpha    float64
	VaR      float64
	ES       float64
	TailMass float64
}
