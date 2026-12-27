package strategy

import (
	"errors"
	"fmt"
	"math"
)

const (
	// tolerance for mean and norm validation
	KILCG07meanTolerance = 1e-6
	KILCG07normTolerance = 1e-6
)

// KILCG07ComputeCorrelationTile computes the correlation (Pearson) between
// two verified centered unit column vectors over a subset of rows specified
// by rowIndices. It returns the bounded correlation value in [-1, 1] or an
// error if inputs are invalid.
//
// Preconditions:
//   - col1 and col2 have the same length.
//   - rowIndices contains indices in [0, len(col1)-1].
//   - col1 and col2 are centered: mean close to 0 within meanTolerance.
//   - col1 and col2 are unit L2 norm: norm close to 1 within normTolerance.
//   - rowIndices is non-empty.
//
// The function does not modify its inputs and computes the dot product over
// the selected indices. The result is clipped to the interval [-1, 1] to
// guard against numerical drift.
func KILCG07ComputeCorrelationTile(col1, col2 []float64, rowIndices []int) (float64, error) {
	if len(col1) != len(col2) {
		return 0, errors.New("column lengths mismatch")
	}
	n := len(col1)
	if len(rowIndices) == 0 {
		return 0, errors.New("rowIndices must not be empty")
	}
	// validate indices
	for _, idx := range rowIndices {
		if idx < 0 || idx >= n {
			return 0, fmt.Errorf("row index %d out of bounds", idx)
		}
	}
	// validate centering
	if !KILCG07isCentered(col1) {
		return 0, errors.New("col1 is not centered")
	}
	if !KILCG07isCentered(col2) {
		return 0, errors.New("col2 is not centered")
	}
	// validate norm
	if !KILCG07isUnitNorm(col1) {
		return 0, errors.New("col1 does not have unit norm")
	}
	if !KILCG07isUnitNorm(col2) {
		return 0, errors.New("col2 does not have unit norm")
	}
	// compute dot product over subset
	dot := 0.0
	for _, idx := range rowIndices {
		dot += col1[idx] * col2[idx]
	}
	// because only subset used, the result may not be fully bounded, clip
	if dot > 1 {
		dot = 1
	} else if dot < -1 {
		dot = -1
	}
	return dot, nil
}

// isCentered checks if the mean of the vector is approximately 0.
func KILCG07isCentered(v []float64) bool {
	if len(v) == 0 {
		return false
	}
	mean := 0.0
	for _, x := range v {
		mean += x
	}
	mean /= float64(len(v))
	return math.Abs(mean) <= KILCG07meanTolerance
}

// isUnitNorm checks if the L2 norm of the vector is approximately 1.
func KILCG07isUnitNorm(v []float64) bool {
	if len(v) == 0 {
		return false
	}
	sumSq := 0.0
	for _, x := range v {
		sumSq += x * x
	}
	norm := math.Sqrt(sumSq)
	return math.Abs(norm-1) <= KILCG07normTolerance
}
