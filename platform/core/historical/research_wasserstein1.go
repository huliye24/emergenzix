package historical

import (
	"errors"
	"math"
	"sort"
)

// MaxSampleSize limits the maximum number of samples accepted.
const T900x150MaxSampleSize = 10000000

// W1Distance computes the empirical Wasserstein-1 (Earth Mover's) distance between
// two finite samples of real numbers. The distance is returned in the same units
// as the observations. The function does not modify the input slices.
//
// The implementation follows the integral of the absolute difference of the
// empirical cumulative distribution functions. It sorts defensive copies of
// the input, then scans the combined support points using a two-pointer
// technique. Complexity is O((n+m)log(n+m)) due to sorting.
//
// Errors are returned for empty input, non-finite samples, or sample sizes
// exceeding MaxSampleSize.
func T900x150W1Distance(a, b []float64) (float64, error) {
	n, m := len(a), len(b)
	if n == 0 || m == 0 {
		return 0, errors.New("samples must be non-empty")
	}
	if n > T900x150MaxSampleSize || m > T900x150MaxSampleSize {
		return 0, errors.New("sample size exceeds maximum allowed")
	}

	// Defensive copies to avoid mutation.
	aCopy := make([]float64, n)
	copy(aCopy, a)
	bCopy := make([]float64, m)
	copy(bCopy, b)

	sort.Float64s(aCopy)
	sort.Float64s(bCopy)

	// Validate finite values.
	for _, v := range aCopy {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, errors.New("sample contains non-finite values")
		}
	}
	for _, v := range bCopy {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, errors.New("sample contains non-finite values")
		}
	}

	i, j := 0, 0
	tA, tB := 0, 0
	var prev float64
	var initialized bool
	var distance float64

	for i < n || j < m {
		// Determine next distinct value.
		var next float64 = math.Inf(1)
		if i < n && aCopy[i] < next {
			next = aCopy[i]
		}
		if j < m && bCopy[j] < next {
			next = bCopy[j]
		}

		// Before moving to next, integrate from prev to next.
		if initialized {
			width := next - prev
			if math.IsNaN(width) || math.IsInf(width, 0) {
				return 0, errors.New("width computation resulted in non-finite value")
			}
			diff := float64(tA)/float64(n) - float64(tB)/float64(m)
			if math.IsNaN(diff) || math.IsInf(diff, 0) {
				return 0, errors.New("cdf difference non-finite")
			}
			segment := math.Abs(diff) * width
			if math.IsNaN(segment) || math.IsInf(segment, 0) {
				return 0, errors.New("segment area non-finite")
			}
			distance += segment
		}

		// Count ties at this next value.
		for i < n && aCopy[i] == next {
			i++
			tA++
		}
		for j < m && bCopy[j] == next {
			j++
			tB++
		}

		prev = next
		initialized = true
	}

	if math.IsInf(distance, 0) || math.IsNaN(distance) {
		return 0, errors.New("final distance non-finite")
	}
	return distance, nil
}
