package strategy

import (
	"errors"
)

// RidgeLossDrop computes the loss increase when constraining coefficient w[j] to zero
// and refitting the remaining coefficients. It returns the increase in loss d
// as well as the refitted coefficient vector rw. On error it returns an
// appropriate error. The function performs Gaussian elimination with partial
// pivoting to solve A*x = e_j to obtain the jth diagonal of A^{-1}.
func KILLC05RidgeLossDrop(A [][]float64, w []float64, j int) (d float64, rw []float64, err error) {
	n := len(A)
	if n == 0 || len(w) != n {
		return 0, nil, errors.New("dim")
	}
	// verify square
	for i := range A {
		if len(A[i]) != n {
			return 0, nil, errors.New("sq")
		}
	}
	if j < 0 || j >= n {
		return 0, nil, errors.New("j")
	}
	// solve A * x = e_j
	e := make([]float64, n)
	e[j] = 1
	x, err := KILLC05solveLinear(A, e)
	if err != nil {
		return 0, nil, err
	}
	// diagonal of inverse
	invDiag := x[j]
	if invDiag <= 1e-12 {
		return 0, nil, errors.New("den")
	}
	wj := w[j]
	d = wj * wj / invDiag
	// refit
	rw = make([]float64, n)
	copy(rw, w)
	rw[j] = 0
	sc := wj / invDiag
	for k := 0; k < n; k++ {
		if k == j {
			continue
		}
		rw[k] = w[k] - x[k]*sc
	}
	return d, rw, nil
}

// solveLinear solves a linear system A * x = b using Gaussian elimination with
// partial pivoting. A must be square. The function returns the solution vector x.
func KILLC05solveLinear(A [][]float64, b []float64) ([]float64, error) {
	n := len(A)
	if n == 0 {
		return nil, errors.New("empty")
	}
	// make copies to avoid mutating inputs
	copyA := make([][]float64, n)
	for i := 0; i < n; i++ {
		copyA[i] = make([]float64, n)
		copy(copyA[i], A[i])
	}
	copyB := make([]float64, n)
	copy(copyB, b)
	const eps = 1e-12
	// forward elimination with partial pivoting
	for i := 0; i < n; i++ {
		// find pivot
		maxIdx := i
		maxVal := KILLC05abs(copyA[i][i])
		for k := i + 1; k < n; k++ {
			val := KILLC05abs(copyA[k][i])
			if val > maxVal {
				maxVal = val
				maxIdx = k
			}
		}
		if maxVal < eps {
			return nil, errors.New("sing")
		}
		// pivot swap if needed
		if maxIdx != i {
			copyA[i], copyA[maxIdx] = copyA[maxIdx], copyA[i]
			copyB[i], copyB[maxIdx] = copyB[maxIdx], copyB[i]
		}
		// normalize pivot row
		pivot := copyA[i][i]
		for j := i; j < n; j++ {
			copyA[i][j] /= pivot
		}
		copyB[i] /= pivot
		// eliminate below
		for k := i + 1; k < n; k++ {
			factor := copyA[k][i]
			if factor == 0 {
				continue
			}
			for j := i; j < n; j++ {
				copyA[k][j] -= factor * copyA[i][j]
			}
			copyB[k] -= factor * copyB[i]
		}
	}
	// back substitution
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		s := copyB[i]
		for j := i + 1; j < n; j++ {
			s -= copyA[i][j] * x[j]
		}
		x[i] = s
	}
	return x, nil
}

func KILLC05abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// End of ridge loss drop logic
