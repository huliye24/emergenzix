package strategy

import (
	"errors"
	"math"
)

// KILLC04SchurMarginalGain computes the marginal gain of adding a new candidate
// to a linear pool with ridge regularisation. Parameters:
// C: SPD matrix (n×n)
// lam: regularisation parameter λ
// b, r: cross vectors (length n)
// a: candidate diagonal entry
// s: target scalar
// n: dimension
// Returns: new coefficient, loss decrease, error
func KILLC04SchurMarginalGain(C []float64, lam float64, b, r []float64, a, s float64, n int) (float64, float64, error) {
	if len(C) != n*n || len(b) != n || len(r) != n {
		return 0, 0, errors.New("dim")
	}
	// Build A = C + λI
	A := make([]float64, n*n)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			idx := i*n + j
			v := C[idx]
			if i == j {
				v += lam
			}
			A[idx] = v
		}
	}

	xb, err := killc04SolveSPD(A, n, b)
	if err != nil {
		return 0, 0, err
	}
	xr, err := killc04SolveSPD(A, n, r)
	if err != nil {
		return 0, 0, err
	}

	if !killc04ResCheck(A, n, xb, b) || !killc04ResCheck(A, n, xr, r) {
		return 0, 0, errors.New("res")
	}

	d := a - killc04Dot(b, xb)
	if d <= 1e-12 {
		return 0, 0, errors.New("schur")
	}
	g := s - killc04Dot(b, xr)
	return g / d, (g * g) / d, nil
}

// killc04SolveSPD solves A x = b for SPD matrix A via Cholesky-like factorisation.
// It returns the solution vector or an error if A is not SPD.
func killc04SolveSPD(A []float64, n int, b []float64) ([]float64, error) {
	mat := make([]float64, len(A))
	copy(mat, A)
	x := make([]float64, n)
	copy(x, b)

	// Forward elimination
	for k := 0; k < n; k++ {
		p := mat[k*n+k]
		if math.Abs(p) < 1e-12 {
			return nil, errors.New("sng")
		}
		for i := k + 1; i < n; i++ {
			f := mat[i*n+k] / p
			for j := k; j < n; j++ {
				mat[i*n+j] -= f * mat[k*n+j]
			}
			x[i] -= f * x[k]
		}
	}

	// Back substitution
	for i := n - 1; i >= 0; i-- {
		sVal := x[i]
		for j := i + 1; j < n; j++ {
			sVal -= mat[i*n+j] * x[j]
		}
		p := mat[i*n+i]
		if math.Abs(p) < 1e-12 {
			return nil, errors.New("sng")
		}
		x[i] = sVal / p
	}
	return x, nil
}

func killc04Dot(a, b []float64) float64 {
	sum := 0.0
	for i := 0; i < len(a); i++ {
		sum += a[i] * b[i]
	}
	return sum
}

func killc04ResCheck(A []float64, n int, x, b []float64) bool {
	max := 0.0
	for i := 0; i < n; i++ {
		s := 0.0
		for j := 0; j < n; j++ {
			s += A[i*n+j] * x[j]
		}
		r := math.Abs(s - b[i])
		if r > max {
			max = r
		}
	}
	return max <= 1e-10
}
