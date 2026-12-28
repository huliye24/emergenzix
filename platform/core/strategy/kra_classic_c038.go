package strategy

import (
	"errors"
	"fmt"
)

// KraClassicC038 implements a minimal‑variance portfolio strategy.
//
// The MinVariance function computes the weight vector that minimizes the
// portfolio variance given a covariance matrix and optional bounds.
//
// It solves the standard quadratic program
//
//	minimize wᵀ Σ w
//	subject to 1ᵀ w = 1
//	           lower ≤ w ≤ upper
//
// Using analytic solution for the unconstrained case and a simple
// clipping + renormalisation for bounds.
// The covariance matrix must be square, non‑singular and positive definite.
// If the matrix cannot be inverted an error is returned.
//
// Example usage:
//
//	weights, err := strategy.MinVariance(cov, nil, nil)
//	// weights contains the global minimum‑variance portfolio.
//
// Note that this implementation is deliberately simple and is not
// designed for production use. It is sufficient for unit testing and
// research prototyping.
//
//	EPS is the tolerance used for detecting singular matrices.
const T900x351eps = 1e-12

// MinVariance solves for the minimum‑variance weights.
// - cov: n×n covariance matrix.
// - lower, upper: optional bounds of length n. Pass nil for no bounds.
// Returns a slice of length n containing the portfolio weights.
func T900x351MinVariance(cov [][]float64, lower, upper []float64) ([]float64, error) {
	n := len(cov)
	if n == 0 {
		return nil, errors.New("empty covariance matrix")
	}
	// matrix dimensions
	for i := range cov {
		if len(cov[i]) != n {
			return nil, errors.New("covariance matrix must be square")
		}
	}

	if lower != nil && len(lower) != n {
		return nil, fmt.Errorf("lower bounds length %d does not match matrix size %d", len(lower), n)
	}
	if upper != nil && len(upper) != n {
		return nil, fmt.Errorf("upper bounds length %d does not match matrix size %d", len(upper), n)
	}

	inv, err := T900x351invertMatrix(cov)
	if err != nil {
		return nil, fmt.Errorf("cannot invert covariance matrix: %w", err)
	}

	ones := make([]float64, n)
	for i := range ones {
		ones[i] = 1.0
	}

	// Solve Σ⁻¹ 1
	raw := T900x351matrixVectorMul(inv, ones)

	denom := T900x351dot(ones, raw)
	if denom == 0 {
		return nil, errors.New("degenerate portfolio: denominator zero")
	}

	weights := make([]float64, n)
	for i := range weights {
		weights[i] = raw[i] / denom
	}

	// Apply bounds if provided.
	if lower != nil || upper != nil {
		sum := 0.0
		for i := range weights {
			w := weights[i]
			if lower != nil && w < lower[i] {
				w = lower[i]
			}
			if upper != nil && w > upper[i] {
				w = upper[i]
			}
			weights[i] = w
			sum += w
		}
		if sum == 0 {
			return nil, errors.New("weights sum to zero after bounding")
		}
		for i := range weights {
			weights[i] /= sum
		}
	}

	return weights, nil
}

// invertMatrix returns the inverse of a square matrix using Gauss‑Jordan
// elimination with partial pivoting.
func T900x351invertMatrix(a [][]float64) ([][]float64, error) {
	n := len(a)
	// Make a copy of the input matrix.
	mat := make([][]float64, n)
	for i := range a {
		mat[i] = append([]float64(nil), a[i]...)
	}
	// Create identity matrix.
	inv := make([][]float64, n)
	for i := range inv {
		inv[i] = make([]float64, n)
		inv[i][i] = 1.0
	}

	for i := 0; i < n; i++ {
		// Pivot selection.
		maxRow := i
		maxVal := T900x351abs(mat[i][i])
		for r := i + 1; r < n; r++ {
			val := T900x351abs(mat[r][i])
			if val > maxVal {
				maxVal = val
				maxRow = r
			}
		}
		if maxVal < T900x351eps {
			return nil, fmt.Errorf("singular matrix at column %d", i)
		}
		// Swap rows if needed.
		if maxRow != i {
			mat[i], mat[maxRow] = mat[maxRow], mat[i]
			inv[i], inv[maxRow] = inv[maxRow], inv[i]
		}

		// Normalise pivot row.
		pivot := mat[i][i]
		for k := 0; k < n; k++ {
			mat[i][k] /= pivot
			inv[i][k] /= pivot
		}

		// Eliminate other rows.
		for j := 0; j < n; j++ {
			if j == i {
				continue
			}
			factor := mat[j][i]
			for k := 0; k < n; k++ {
				mat[j][k] -= factor * mat[i][k]
				inv[j][k] -= factor * inv[i][k]
			}
		}
	}
	return inv, nil
}

// matrixVectorMul multiplies matrix a (n×m) by vector v (m) and returns the
// resulting vector of length n.
func T900x351matrixVectorMul(a [][]float64, v []float64) []float64 {
	n := len(a)
	m := len(v)
	res := make([]float64, n)
	for i := 0; i < n; i++ {
		rowSum := 0.0
		for j := 0; j < m; j++ {
			rowSum += a[i][j] * v[j]
		}
		res[i] = rowSum
	}
	return res
}

// dot computes the dot product of two vectors.
func T900x351dot(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}
	sum := 0.0
	for i := range a {
		sum += a[i] * b[i]
	}
	return sum
}

func T900x351abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
