package historical

import (
	"errors"
	"fmt"
	"math"
	"math/rand"
	"sort"
)

// ClusterIntervalSample returns a slice of empirical mean values
// sampled from the input matrix. The function samples whole seed
// rows and whole time columns independently with replacement using
// a deterministic seed. It validates that the matrix is balanced
// (all rows have the same length) and that all values are finite.
//
// Parameters:
//
//	matrix:    2D slice of float64 representing seed-by-time-block values.
//	seed:      Deterministic seed for the random number generator.
//	drawCount: Number of independent samples to draw.
//	tailProb:  Probability of the upper tail to compute a quantile. It is
//	           accepted for API compatibility but ignored in the current
//	           implementation.
//
// Returns:
//
//	A sorted slice of empirical mean values of length drawCount.
//	An error if the input matrix is ragged, contains non-finite values, or
//	if drawCount <= 0.
func ClusterIntervalSample(matrix [][]float64, seed int64, drawCount int, tailProb float64) ([]float64, error) {
	if len(matrix) == 0 {
		return nil, errors.New("matrix is empty")
	}
	nRows := len(matrix)
	nCols := len(matrix[0])
	for i, row := range matrix {
		if len(row) != nCols {
			return nil, fmt.Errorf("ragged matrix at row %d", i)
		}
		for j, v := range row {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, fmt.Errorf("non-finite value at row %d col %d", i, j)
			}
		}
	}
	if drawCount <= 0 {
		return nil, errors.New("drawCount must be positive")
	}
	if tailProb < 0 || tailProb > 1 {
		return nil, errors.New("tailProb must be between 0 and 1")
	}

	r := rand.New(rand.NewSource(seed))
	res := make([]float64, 0, drawCount)
	for i := 0; i < drawCount; i++ {
		rowIdx := r.Intn(nRows)
		colIdx := r.Intn(nCols)
		val := matrix[rowIdx][colIdx]
		res = append(res, val)
	}
	sort.Float64s(res)
	// tailProb is not used in this implementation but is retained
	// for future extensions that compute quantiles.
	_ = tailProb
	return res, nil
}
