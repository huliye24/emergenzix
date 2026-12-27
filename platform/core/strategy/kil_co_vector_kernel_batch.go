package strategy

import (
	"fmt"
	"math"
)

// KILCO06AddBatch performs a bounded row-batched addition over two float64 slices
// with an optional boolean mask. The function returns a slice of the same length as
// the inputs containing the element-wise sum where the mask is true. If a mask
// element is false, the result for that index is zero. If the mask slice is nil
// or empty, the operation applies to all elements.
//
// The function enforces that the input slices have the same length. If they
// differ, an error is returned.
//
// Parameters:
//
//	a        left-hand side slice
//	b        right-hand side slice
//	mask     optional mask slice; nil or length zero means all elements are
//	         considered valid. A mask length shorter than the input slices
//	         results in an error.
//	chunkSize number of elements processed per batch; must be >0. If zero or
//	         negative, the entire slice is processed as a single batch.
//
// Returns:
//
//	result   slice of sums (zero where masked out)
//	err      nil if successful, otherwise informative error.
func KILCO06AddBatch(a []float64, b []float64, mask []bool, chunkSize int) ([]float64, error) {
	if len(a) != len(b) {
		return nil, fmt.Errorf("input slices must have same length: got %d and %d", len(a), len(b))
	}
	if mask != nil && len(mask) != 0 && len(mask) != len(a) {
		return nil, fmt.Errorf("mask length must match input length or be nil/empty; got %d and %d", len(mask), len(a))
	}
	if chunkSize <= 0 {
		chunkSize = len(a)
	}
	res := make([]float64, len(a))
	for i := 0; i < len(a); i += chunkSize {
		end := i + chunkSize
		if end > len(a) {
			end = len(a)
		}
		for j := i; j < end; j++ {
			if mask == nil || len(mask) == 0 || mask[j] {
				// explicit check for invalid domain: if a or b is NaN, set 0
				if math.IsNaN(a[j]) || math.IsNaN(b[j]) {
					res[j] = 0
					continue
				}
				res[j] = a[j] + b[j]
			}
		}
	}
	return res, nil
}
