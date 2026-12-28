package strategy

import (
	"errors"
	"math"
)

// tolerance for floating point comparisons
const KILSN01eps = 1e-8

// ValidatePCA validates a PCA decomposition.
// A is the input symmetric matrix, eigenvalues is a slice of eigenvalues
// (sorted descending is preferable but not enforced), and eigenvectors
// is an n×n matrix whose columns are the eigenvectors corresponding to
// the eigenvalues. The eigenvectors must be orthonormal.
//
// Returns nil on success or an error describing the first detected failure.
func KILSN01ValidatePCA(A [][]float64, eigenvalues []float64, eigenvectors [][]float64) error {
	n := len(A)
	if n == 0 {
		return errors.New("matrix is empty")
	}
	// Check square
	if len(A[0]) != n {
		return errors.New("matrix A is not square")
	}
	// Check dimensions
	if len(eigenvalues) != n {
		return errors.New("eigenvalues length does not match matrix size")
	}
	if len(eigenvectors) != n || len(eigenvectors[0]) != n {
		return errors.New("eigenvectors matrix has incorrect dimensions")
	}
	// Check finite
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if math.IsNaN(A[i][j]) || math.IsInf(A[i][j], 0) {
				return errors.New("matrix contains NaN or Inf")
			}
		}
	}
	// Symmetry check
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if math.Abs(A[i][j]-A[j][i]) > KILSN01eps {
				return errors.New("matrix A is not symmetric")
			}
		}
	}
	// Eigenvector orthonormality
	for i := 0; i < n; i++ {
		vi := KILSN01getColumn(eigenvectors, i)
		if math.Abs(KILSN01dot(vi, vi)-1.0) > KILSN01eps {
			return errors.New("eigenvectors are not unit length")
		}
		for j := i + 1; j < n; j++ {
			vj := KILSN01getColumn(eigenvectors, j)
			if math.Abs(KILSN01dot(vi, vj)) > KILSN01eps {
				return errors.New("eigenvectors are not orthogonal")
			}
		}
	}
	// Positive semi-definite check via eigenvalues
	for _, λ := range eigenvalues {
		if λ < -KILSN01eps {
			return errors.New("matrix is not positive semi-definite (negative eigenvalue)")
		}
	}
	// Eigen residuals
	for k := 0; k < n; k++ {
		λ := eigenvalues[k]
		vk := KILSN01getColumn(eigenvectors, k)
		Av := KILSN01matVecMul(A, vk)
		// λ*v
		λv := make([]float64, n)
		for i := 0; i < n; i++ {
			λv[i] = λ * vk[i]
		}
		// residual Av - λv
		var res float64
		for i := 0; i < n; i++ {
			diff := Av[i] - λv[i]
			res += diff * diff
		}
		if math.Sqrt(res) > KILSN01eps*math.Max(1.0, math.Abs(λ)) {
			return errors.New("eigen residual too large")
		}
	}
	// Reconstruction check: A ≈ VDVᵀ
	// Compute reconstructed matrix
	reconstruct := make([][]float64, n)
	for i := 0; i < n; i++ {
		reconstruct[i] = make([]float64, n)
	}
	for i := 0; i < n; i++ {
		vi := KILSN01getColumn(eigenvectors, i)
		for j := 0; j < n; j++ {
			vj := KILSN01getColumn(eigenvectors, j)
			reconstruct[i][j] += eigenvalues[i] * KILSN01dot(vi, vj)
		}
	}
	// Compare
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if math.Abs(A[i][j]-reconstruct[i][j]) > KILSN01eps*math.Max(1.0, math.Abs(A[i][j])) {
				return errors.New("reconstruction error too large")
			}
		}
	}
	// Explained variance: sum eigenvalues equals trace
	var trace float64
	var sumEv float64
	for i := 0; i < n; i++ {
		trace += A[i][i]
		sumEv += eigenvalues[i]
	}
	if math.Abs(trace-sumEv) > KILSN01eps*math.Max(1.0, math.Abs(trace)) {
		return errors.New("sum of eigenvalues does not equal matrix trace")
	}
	return nil
}

// getColumn returns the k-th column of matrix m.
func KILSN01getColumn(m [][]float64, k int) []float64 {
	n := len(m)
	col := make([]float64, n)
	for i := 0; i < n; i++ {
		col[i] = m[i][k]
	}
	return col
}

// dot computes dot product of two vectors.
func KILSN01dot(a, b []float64) float64 {
	var sum float64
	for i := 0; i < len(a); i++ {
		sum += a[i] * b[i]
	}
	return sum
}

// matVecMul multiplies matrix A (n×n) with vector x (n).
func KILSN01matVecMul(A [][]float64, x []float64) []float64 {
	n := len(A)
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		var sum float64
		for j := 0; j < n; j++ {
			sum += A[i][j] * x[j]
		}
		out[i] = sum
	}
	return out
}
