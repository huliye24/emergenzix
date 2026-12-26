package historical

import (
	"errors"
	"math"
	"sort"
)

// CRPS computes the Continuous Ranked Probability Score for a univariate
// probability forecast represented as a set of samples.  The forecast is
// interpreted as the empirical distribution of the provided samples.
//
// Data requirements:
//   - samples must contain at least one finite value.
//   - observation must be a finite float64.
//
// The score is non‑negative, and for deterministic forecasts (single sample)
// it reduces to the absolute error abs(sample - observation).
//
// If the input does not satisfy the requirements, an error is returned.
func CRPS(samples []float64, observation float64) (float64, error) {
	n := len(samples)
	if n == 0 {
		return 0, errors.New("CRPS: no samples provided")
	}
	if !r225Finite(observation) {
		return 0, errors.New("CRPS: observation is not a finite number")
	}
	// Validate samples are finite.
	for _, s := range samples {
		if !r225Finite(s) {
			return 0, errors.New("CRPS: sample contains non‑finite number")
		}
	}

	// Work on a sorted copy.
	sorted := make([]float64, n)
	copy(sorted, samples)
	sort.Float64s(sorted)

	// Compute sum of absolute deviations from the observation.
	var sumObs float64
	for _, s := range sorted {
		sumObs += math.Abs(s - observation)
	}

	// Compute the pairwise absolute difference sum efficiently.
	// For sorted values, sum_{i<j}(x_j - x_i) = Σ_{k=1}^n (2k - n - 1)*x_k
	var pairSum float64
	for i, x := range sorted {
		k := i + 1
		pairSum += (float64(2*k) - float64(n) - 1) * x
	}

	// CRPS formula:  (1/n) Σ |x_i - y|  -  (1/(n^2)) Σ_{i<j} (x_j - x_i)
	crps := (sumObs / float64(n)) - (pairSum / float64(n*n))
	return crps, nil
}

func r225Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
