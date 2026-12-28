package strategy

import (
	"errors"
	"fmt"
)

// RiskParityC017 implements a simple risk‑parity calculation for the
// classic C017 strategy. It provides deterministic, offline behaviour
// suitable for unit testing and offline diagnostics.
//
// The implementation follows the standard risk‑parity definition:
//   1. Compute the inverse of the covariance matrix.
//   2. Sum each row of the inverse (the asset‑level marginal risk
//      contributions).
//   3. Normalise the row sums to derive the portfolio weights.
//
// The function is fully deterministic and does not rely on external
// packages beyond the standard library.

// RiskParityWeights returns a weight vector that sums to 1.0 based on the
// provided covariance matrix. It returns an error when the matrix is not
// square or cannot be inverted.
func T900x332RiskParityWeights(cov [][]float64) ([]float64, error) {
	n := len(cov)
	if n == 0 {
		return nil, errors.New("covariance matrix is empty")
	}
	for i, row := range cov {
		if len(row) != n {
			return nil, fmt.Errorf("covariance matrix row %d length %d != %d", i, len(row), n)
		}
	}

	inv, err := T900x332invertMatrix(cov)
	if err != nil {
		return nil, err
	}
	// Compute row sums of the inverse matrix.
	rowSums := make([]float64, n)
	var total float64
	for i := 0; i < n; i++ {
		var sum float64
		for j := 0; j < n; j++ {
			sum += inv[i][j]
		}
		rowSums[i] = sum
		total += sum
	}
	if total == 0 {
		return nil, errors.New("resulting total marginal risk is zero")
	}
	weights := make([]float64, n)
	for i := 0; i < n; i++ {
		weights[i] = rowSums[i] / total
	}
	return weights, nil
}

// invertMatrix performs a Gaussian elimination based matrix inversion.
// The algorithm uses partial pivoting for numerical stability.
func T900x332invertMatrix(a [][]float64) ([][]float64, error) {
	n := len(a)
	// Create a copy of a to avoid mutating the original.
	mat := make([][]float64, n)
	for i := 0; i < n; i++ {
		mat[i] = make([]float64, n)
		copy(mat[i], a[i])
	}
	// Augment with identity.
	aug := make([][]float64, n)
	for i := 0; i < n; i++ {
		aug[i] = make([]float64, 2*n)
		for j := 0; j < n; j++ {
			aug[i][j] = mat[i][j]
		}
		aug[i][n+i] = 1
	}

	// Forward elimination with partial pivoting.
	for k := 0; k < n; k++ {
		// Find pivot.
		maxRow := k
		maxVal := T900x332abs(aug[k][k])
		for r := k + 1; r < n; r++ {
			if v := T900x332abs(aug[r][k]); v > maxVal {
				maxVal = v
				maxRow = r
			}
		}
		if maxVal == 0 {
			return nil, errors.New("covariance matrix is singular")
		}
		if maxRow != k {
			aug[k], aug[maxRow] = aug[maxRow], aug[k]
		}
		// Normalize pivot row.
		pivot := aug[k][k]
		for j := 0; j < 2*n; j++ {
			aug[k][j] /= pivot
		}
		// Eliminate other rows.
		for i := 0; i < n; i++ {
			if i == k {
				continue
			}
			factor := aug[i][k]
			for j := 0; j < 2*n; j++ {
				aug[i][j] -= factor * aug[k][j]
			}
		}
	}

	// Extract inverse from augmented matrix.
	inv := make([][]float64, n)
	for i := 0; i < n; i++ {
		inv[i] = make([]float64, n)
		copy(inv[i], aug[i][n:])
	}
	return inv, nil
}

func T900x332abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
