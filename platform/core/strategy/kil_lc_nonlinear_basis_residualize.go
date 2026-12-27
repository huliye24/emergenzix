package strategy

import (
	"errors"
	"math"
	"strconv"
)

// KILLC08NonlinearResidual computes the killc08Norm of the residual of projecting an
// additional interaction basis onto an existing linear factor span.
//
// Parameters:
//
//	trainCoeffs: validated trained coefficients for the linear factor model;
//	             must not be nil.
//	interaction: a vector representing the interaction basis (e.g., product of two factors).
//	span: a matrix represented as a slice of vectors, each vector having the same length
//	      as the interaction vector. The span represents the existing linear factor support.
//
// The function projects the interaction onto the span using ordinary least squares
// (normal equations) and returns the Euclidean killc08Norm of the residual.
// It performs bounds checking and returns an error when dimensions are incompatible
// or when the span contains zero‑variance vectors. The input slices are treated
// as immutable; the function does not modify them.
// The returned residual killc08Norm is zero (up to machine epsilon) if the interaction
// lies in the span, and equals the interaction killc08Norm when the interaction is
// orthogonal to the span.
func KILLC08NonlinearResidual(trainCoeffs []float64, interaction []float64, span [][]float64) (float64, error) {
	if trainCoeffs == nil {
		return 0, errors.New("trainCoeffs must not be nil")
	}
	n := len(interaction)
	if n == 0 {
		return 0, errors.New("interaction vector cannot be empty")
	}
	k := len(span)
	if k == 0 {
		// no span: residual is the whole interaction
		return killc08Norm(interaction), nil
	}
	// check vector lengths
	for i, vec := range span {
		if len(vec) != n {
			return 0, errors.New("span vector length mismatch at index " + strconv.Itoa(i))
		}
	}

	// Build normal equations ATA * c = ATb
	ATA := make([][]float64, k)
	for i := range ATA {
		ATA[i] = make([]float64, k)
	}
	ATb := make([]float64, k)
	for i, vi := range span {
		for j, vj := range span {
			ATA[i][j] += killc08Dot(vi, vj)
		}
		ATb[i] += killc08Dot(vi, interaction)
	}

	c, err := killc08SolveLinearSystem(ATA, ATb)
	if err != nil {
		return 0, err
	}

	// projection p = span * c
	p := make([]float64, n)
	for i, vi := range span {
		for j := 0; j < n; j++ {
			p[j] += vi[j] * c[i]
		}
	}
	r := killc08Subtract(interaction, p)
	return killc08Norm(r), nil
}

func killc08Dot(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

func killc08Norm(v []float64) float64 {
	return math.Sqrt(killc08Dot(v, v))
}

func killc08Subtract(a, b []float64) []float64 {
	res := make([]float64, len(a))
	for i := range a {
		res[i] = a[i] - b[i]
	}
	return res
}

func killc08SolveLinearSystem(A [][]float64, b []float64) ([]float64, error) {
	n := len(A)
	// copy matrix and b to avoid mutation
	aug := make([][]float64, n)
	for i := 0; i < n; i++ {
		aug[i] = make([]float64, n+1)
		copy(aug[i], A[i])
		aug[i][n] = b[i]
	}
	// Gaussian elimination with partial pivoting
	for i := 0; i < n; i++ {
		// pivot selection
		maxRow := i
		maxVal := math.Abs(aug[i][i])
		for r := i + 1; r < n; r++ {
			if v := math.Abs(aug[r][i]); v > maxVal {
				maxVal = v
				maxRow = r
			}
		}
		if maxVal < 1e-15 {
			return nil, errors.New("matrix is singular or nearly singular")
		}
		if maxRow != i {
			aug[i], aug[maxRow] = aug[maxRow], aug[i]
		}
		piv := aug[i][i]
		for c := i; c <= n; c++ {
			aug[i][c] /= piv
		}
		for r := i + 1; r < n; r++ {
			factor := aug[r][i]
			for c := i; c <= n; c++ {
				aug[r][c] -= factor * aug[i][c]
			}
		}
	}
	// back substitution
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		sum := aug[i][n]
		for c := i + 1; c < n; c++ {
			sum -= aug[i][c] * x[c]
		}
		x[i] = sum
	}
	return x, nil
}
