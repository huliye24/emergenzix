package historical

import (
	"errors"
	"math"
	"sort"
)

// KSResult holds the Empirical Kolmogorov–Smirnov distance result.
// D is the supremum of absolute difference between empirical CDFs.
// Coordinate is the smallest value on the pooled support where D is attained.
// SizeA and SizeB give the sample sizes, in input order.
// All fields are read‑only.
//
// The function does not modify the input slices.
// For any NaN or +/-Inf value, ErrInvalidKSInput is returned.
// At each shared coordinate both empirical CDFs advance before comparison.
//
// Example:
//
//	d, err := KSDistance([]float64{1,2,3}, []float64{1,2,3})
//	// d.D == 0, d.Coordinate == 1
type KSResult struct {
	SizeA      int
	SizeB      int
	D          float64
	Coordinate float64
}

var ErrInvalidKSInput = errors.New("invalid input: slice contains non‑finite value or is empty")

// ksIsFinite reports whether v is a finite float64.
func ksIsFinite(v float64) bool {
	return !math.IsNaN(v) && v != math.Inf(1) && v != math.Inf(-1)
}

// KSDistance computes the empirical Kolmogorov–Smirnov distance between
// two samples a and b. It returns a KSResult describing the distance and
// the earliest support point achieving it. The function does not modify
// the provided slices.
func KSDistance(a, b []float64) (*KSResult, error) {
	// Validate non-empty
	if len(a) == 0 || len(b) == 0 || len(a) > 1000000 || len(b) > 1000000 {
		return nil, ErrInvalidKSInput
	}
	// Defensive copies and validation
	na := append([]float64(nil), a...)
	for _, v := range na {
		if !ksIsFinite(v) {
			return nil, ErrInvalidKSInput
		}
	}
	nb := append([]float64(nil), b...)
	for _, v := range nb {
		if !ksIsFinite(v) {
			return nil, ErrInvalidKSInput
		}
	}

	sort.Float64s(na)
	sort.Float64s(nb)

	// Build pooled support of unique sorted values

	// Compare integer numerators to keep the first maximum even for rational ties.
	var best int64 = -1
	var at float64
	i, j := 0, 0
	for i < len(na) || j < len(nb) {
		var x float64
		if j == len(nb) || i < len(na) && na[i] <= nb[j] {
			x = na[i]
		} else {
			x = nb[j]
		}
		for i < len(na) && na[i] == x {
			i++
		}
		for j < len(nb) && nb[j] == x {
			j++
		}
		gap := int64(i)*int64(len(b)) - int64(j)*int64(len(a))
		if gap < 0 {
			gap = -gap
		}
		if gap > best {
			best, at = gap, x
		}
	}
	return &KSResult{len(a), len(b), float64(best) / (float64(len(a)) * float64(len(b))), at}, nil
}
