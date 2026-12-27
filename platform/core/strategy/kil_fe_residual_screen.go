package strategy

import (
	"fmt"
	"math"
)

// KILFEResidualScreen computes a bounded normalized dot product between two residual vectors.
// The result is constrained to the interval [-1, 1].
//
// Requirements
//   - target and candidate must have identical length.
//   - all elements must be finite (not NaN or Inf).
//   - both vectors must have non‑zero Euclidean norm; otherwise the result is
//     undefined.
//
// The function returns an error if any of the above conditions are violated.
func KILFEResidualScreen(target, candidate []float64) (float64, error) {
	if len(target) != len(candidate) {
		return 0, fmt.Errorf("length mismatch: %d vs %d", len(target), len(candidate))
	}
	var (
		dot   float64
		normT float64
		normC float64
	)
	for i := 0; i < len(target); i++ {
		t := target[i]
		c := candidate[i]
		if math.IsNaN(t) || math.IsInf(t, 0) || math.IsNaN(c) || math.IsInf(c, 0) {
			return 0, fmt.Errorf("non-finite value at index %d", i)
		}
		dot += t * c
		normT += t * t
		normC += c * c
	}
	if normT == 0 || normC == 0 {
		return 0, fmt.Errorf("zero-norm vector encountered (unknown result)")
	}

	score := dot / math.Sqrt(normT*normC)
	// Bound to [-1,1] and avoid floating-point drift.
	const eps = 1e-12
	if score > 1-eps {
		score = 1 - eps
	} else if score < -1+eps {
		score = -1 + eps
	}
	return score, nil
}
