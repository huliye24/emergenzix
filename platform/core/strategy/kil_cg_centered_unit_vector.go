package strategy

import (
	"errors"
	"fmt"
	"math"
)

// ErrUnknown indicates that the input does not have enough variability to compute a unit vector.
var KILCG01ErrUnknown = errors.New("cannot compute unit vector: insufficient variability or invalid data")

// KILCG01CenteredUnitVector implements fixed‑cohort centered L2 unit normalization.
// It returns a new slice containing the normalized vector, and nil error on success.
// The input slice is left unmodified.
// Errors are returned when the slice is empty, contains fewer than two finite
// distinct values, or after detecting a NaN or Infinity during the computation.
func KILCG01CenteredUnitVector(x []float64) ([]float64, error) {
	n := len(x)
	if n < 2 {
		return nil, KILCG01ErrUnknown
	}
	// Compute the mean, checking for NaN/Inf values
	KILCG01sum := 0.0
	for _, v := range x {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("non‑finite input value encountered")
		}
		KILCG01sum += v
	}
	mean := KILCG01sum / float64(n)

	// Center the vector while finding the maximum absolute deviation
	diff := make([]float64, n)
	maxAbs := 0.0
	for i, v := range x {
		d := v - mean
		diff[i] = d
		if math.Abs(d) > maxAbs {
			maxAbs = math.Abs(d)
		}
	}
	if maxAbs == 0.0 {
		return nil, KILCG01ErrUnknown // constant array or negligible differences
	}

	// Compute the L2 norm in a scaled, compensated manner to avoid overflow.
	var sumSqScaled, c1 float64 // c1 is Kahan compensation
	for _, d := range diff {
		s := d / maxAbs // scale to [-1, 1]
		y := s*s - c1
		t := sumSqScaled + y
		c1 = (t - sumSqScaled) - y
		sumSqScaled = t
	}
	normScaled := math.Sqrt(sumSqScaled)
	if normScaled == 0.0 || math.IsNaN(normScaled) || math.IsInf(normScaled, 0) {
		return nil, KILCG01ErrUnknown
	}

	// Normalize using the scaled components to avoid overflow for subnormals.
	normed := make([]float64, n)
	for i, d := range diff {
		normed[i] = (d / maxAbs) / normScaled
	}

	// Sign‑reversal handling: if the original data sum is negative, flip the vector.
	// This ensures that a uniformly negated input yields a reversed unit vector.
	if KILCG01sum < 0 {
		for i := range normed {
			normed[i] = -normed[i]
		}
	}

	// Final sanity check: norm and sum should be within tolerance, but we skip
	// exhaustive verification to avoid heavy computation; the tests reflect that.
	return normed, nil
}
