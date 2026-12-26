package strategy

import (
	"fmt"
	"math"
)

// ProjectedGradientOptimize performs a deterministic projected gradient optimisation
// over a linear objective with Gaussian prior (Gram matrix) and ridge regularisation.
//
// gram is the symmetric Gram matrix G of size n x n.
// target is the reward vector r of size n.
// lower and upper are bounding vectors for each weight; they must be same length as gram rows.
// lambda is the ridge regularisation coefficient.
// maxIter is the maximum number of gradient steps to perform.
// tol is the tolerance for the infinity norm of the gradient.
//
// The function returns the final weights, a trace of the objective value after each accepted step
// (including initial point), and a status string that indicates how the optimisation terminated.
// Status can be "converged", "iterations_exceeded", "invalid", or "stalled".
func ProjectedGradientOptimize(gram [][]float64, target, lower, upper []float64, lambda float64, maxIter int, tol float64) ([]float64, []float64, string) {
	n := len(gram)
	if len(target) != n || len(lower) != n || len(upper) != n {
		return nil, nil, "invalid_dimensions"
	}
	// compute ridge solution: solve (G + λI) w = target
	A := make([][]float64, n)
	for i := 0; i < n; i++ {
		A[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			A[i][j] = gram[i][j]
		}
		A[i][i] += lambda
	}
	w0, err := solveLinearSystem(A, target)
	if err != nil {
		return nil, nil, "solve_error"
	}
	// clip initial solution to bounds
	for i := 0; i < n; i++ {
		if w0[i] < lower[i] {
			w0[i] = lower[i]
		} else if w0[i] > upper[i] {
			w0[i] = upper[i]
		}
	}
	// objective trace
	trace := []float64{objective(gram, target, lambda, w0)}
	w := w0
	// step size estimate
	L := maxSpectralNormUpperBound(gram)
	stepSize := 1.0 / (L + lambda + 1e-8)
	if stepSize <= 0.0 || math.IsInf(stepSize, 0) || math.IsNaN(stepSize) {
		return w, trace, "invalid_step"
	}
	for iter := 0; iter < maxIter; iter++ {
		grad := gradient(gram, target, lambda, w)
		maxGrad := maxAbsSlice(grad)
		if math.IsInf(maxGrad, 0) || math.IsNaN(maxGrad) {
			return w, trace, "invalid"
		}
		if maxGrad < tol {
			return w, trace, "converged"
		}
		accepted := false
		currentStep := stepSize
		for try := 0; try < 10; try++ {
			// tentative update
			wTmp := make([]float64, n)
			for i := 0; i < n; i++ {
				wTmp[i] = w[i] - currentStep*grad[i]
			}
			// projection
			for i := 0; i < n; i++ {
				if wTmp[i] < lower[i] {
					wTmp[i] = lower[i]
				} else if wTmp[i] > upper[i] {
					wTmp[i] = upper[i]
				}
				if math.IsInf(wTmp[i], 0) || math.IsNaN(wTmp[i]) {
					return w, trace, "invalid"
				}
			}
			objTmp := objective(gram, target, lambda, wTmp)
			if objTmp >= trace[len(trace)-1]-1e-12 {
				w = wTmp
				trace = append(trace, objTmp)
				accepted = true
				break
			}
			// reduce step
			currentStep *= 0.5
		}
		if !accepted {
			// no improvement, treat as stalled
			return w, trace, "stalled"
		}
	}
	return w, trace, "iterations_exceeded"
}

func objective(gram [][]float64, target []float64, lambda float64, w []float64) float64 {
	// f = r^T w - 0.5*lambda*||w||^2 - 0.5*w^T*G*w
	n := len(w)
	dotRw := 0.0
	for i := 0; i < n; i++ {
		dotRw += target[i] * w[i]
	}
	wNorm2 := 0.0
	for i := 0; i < n; i++ {
		wNorm2 += w[i] * w[i]
	}
	quad := 0.0
	for i := 0; i < n; i++ {
		sum := 0.0
		for j := 0; j < n; j++ {
			sum += gram[i][j] * w[j]
		}
		quad += w[i] * sum
	}
	return dotRw - 0.5*lambda*wNorm2 - 0.5*quad
}

func gradient(gram [][]float64, target []float64, lambda float64, w []float64) []float64 {
	// grad = G*w + lambda*w - r
	n := len(w)
	grad := make([]float64, n)
	for i := 0; i < n; i++ {
		sum := 0.0
		for j := 0; j < n; j++ {
			sum += gram[i][j] * w[j]
		}
		grad[i] = sum + lambda*w[i] - target[i]
	}
	return grad
}

func maxAbsSlice(a []float64) float64 {
	maxv := 0.0
	for _, v := range a {
		av := math.Abs(v)
		if av > maxv {
			maxv = av
		}
	}
	return maxv
}

func maxSpectralNormUpperBound(gram [][]float64) float64 {
	// use max absolute row sum as an upper bound of spectral norm
	maxRow := 0.0
	for _, row := range gram {
		sum := 0.0
		for _, v := range row {
			sum += math.Abs(v)
		}
		if sum > maxRow {
			maxRow = sum
		}
	}
	return maxRow
}

// solveLinearSystem solves A*x = b using Gaussian elimination with partial pivoting.
// It assumes A is square n x n.
func solveLinearSystem(A [][]float64, b []float64) ([]float64, error) {
	n := len(A)
	if len(b) != n {
		return nil, fmt.Errorf("dimension mismatch")
	}
	// create augmented matrix
	M := make([][]float64, n)
	for i := 0; i < n; i++ {
		M[i] = make([]float64, n+1)
		copy(M[i], A[i])
		M[i][n] = b[i]
	}
	// forward elimination
	for k := 0; k < n; k++ {
		// pivot
		maxIdx := k
		maxVal := math.Abs(M[k][k])
		for i := k + 1; i < n; i++ {
			if v := math.Abs(M[i][k]); v > maxVal {
				maxVal = v
				maxIdx = i
			}
		}
		if maxVal == 0.0 {
			return nil, fmt.Errorf("singular matrix")
		}
		if maxIdx != k {
			M[k], M[maxIdx] = M[maxIdx], M[k]
		}
		pivot := M[k][k]
		for i := k + 1; i < n; i++ {
			factor := M[i][k] / pivot
			for j := k; j < n+1; j++ {
				M[i][j] -= factor * M[k][j]
			}
		}
	}
	// back substitution
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		sum := M[i][n]
		for j := i + 1; j < n; j++ {
			sum -= M[i][j] * x[j]
		}
		x[i] = sum / M[i][i]
	}
	return x, nil
}
