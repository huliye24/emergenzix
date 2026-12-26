package strategy

import "errors"

// ComputeCorrelationGram computes the standardized correlation Gram matrix C, the
// cross‑product vector r, the mean squared target y2, and a simple support count.
//
// X is expected to be a slice of *p* features with *N* rows (samples). The caller
// must supply columns that are already standardized (zero mean, unit variance).
// y is the target vector of length N.
//
// The returned values are computed as:
//   C = (Xᵀ X) / N
//   r = (Xᵀ y) / N
//   y2 = (yᵀ y) / N
//   support = N   // number of rows
// If the dimensionality of X and y mismatches, an error is returned.
func ComputeCorrelationGram(X [][]float64, y []float64) (C [][]float64, r []float64, y2 float64, support int, err error) {
	n := len(y)
	if n == 0 {
		return nil, nil, 0, 0, errors.New(`empty target vector`)
	}
	if len(X) != n {
		return nil, nil, 0, 0, errors.New(`row count mismatch between X and y`)
	}
	p := len(X[0])
	// validate all rows are same length
	for _, row := range X {
		if len(row) != p {
			return nil, nil, 0, 0, errors.New(`inconsistent column count in X`)
		}
	}
	// allocate
	C = make([][]float64, p)
	for i := range C {
		C[i] = make([]float64, p)
	}
	r = make([]float64, p)
	y2Sum := 0.0
	for i := 0; i < n; i++ {
		yi := y[i]
		y2Sum += yi * yi
		xi := X[i]
		for j := 0; j < p; j++ {
			r[j] += xi[j] * yi
			for k := 0; k < p; k++ {
				C[j][k] += xi[j] * xi[k]
			}
		}
	}
	invN := 1.0 / float64(n)
	for j := 0; j < p; j++ {
		r[j] *= invN
		for k := 0; k < p; k++ {
			C[j][k] *= invN
		}
	}
	y2 = y2Sum * invN
	support = n
	return C, r, y2, support, nil
}

// isSymmetric checks if a square matrix is symmetric within a tolerance.
func isSymmetric(M [][]float64, tol float64) bool {
	n := len(M)
	for i := 0; i < n; i++ {
		if len(M[i]) != n {
			return false
		}
		for j := i + 1; j < n; j++ {
			if abs(M[i][j]-M[j][i]) > tol {
				return false
			}
		}
	}
	return true
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
