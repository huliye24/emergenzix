package historical

import (
	"errors"
	"math"
	"math/rand"
	"sort"
	"time"
)

// SplitConformalQuantile computes the kth order statistic of the supplied
// residuals in a split‑conformal way. The residuals must be non‑negative and
// finite. The "times" slice should contain the known time for each residual
// and must be on or before the supplied cutoff; this mimics the requirement
// that only calibrated past data be used.
//
// k is ceil((n+1)*(1-alpha)) where n is len(residuals). The function returns
// the kth smallest residual (1‑based). If k>n the calibration set is
// insufficient and an error is returned.
//
// The function does not mutate the caller's data: a new slice is sorted.
func SplitConformalQuantile(residuals []float64, times []time.Time, cutoff time.Time, alpha float64) (float64, error) {
	if len(residuals) == 0 {
		return 0, errors.New("no residuals provided")
	}
	if len(residuals) != len(times) {
		return 0, errors.New("residuals and times slice lengths mismatch")
	}
	if math.IsNaN(alpha) || alpha <= 0 || alpha >= 1 {
		return 0, errors.New("alpha must be in (0,1)")
	}

	// Validate residuals and times
	for i, r := range residuals {
		if r < 0 {
			return 0, errors.New("negative residual encountered")
		}
		if math.IsNaN(r) || math.IsInf(r, 0) {
			return 0, errors.New("invalid residual value")
		}

		if times[i].After(cutoff) {
			return 0, errors.New("residual known time is after cutoff")
		}
	}

	// Compute k
	n := float64(len(residuals))
	k := int(math.Ceil((n + 1) * (1 - alpha)))
	if k == 0 || k > len(residuals) {
		return 0, errors.New("insufficient calibration data for requested alpha")
	}

	// Make a copy to avoid mutating input
	sorted := make([]float64, len(residuals))
	copy(sorted, residuals)
	sort.Float64s(sorted)

	return sorted[k-1], nil
}

// The following is a very small deterministic but randomly shuffle helper
// used only in testing to demonstrate permutation invariance of result.
func shuffleFloat64s(s []float64) {
	for i := len(s) - 1; i > 0; i-- {
		i1 := int(rand.Int63n(int64(i + 1)))
		s[i], s[i1] = s[i1], s[i]
	}
}

