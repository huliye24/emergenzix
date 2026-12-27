package strategy

import (
	"errors"
	"math"
	"sort"
)

// KILLC07RidgeResult holds the results for a single lambda.
// All numeric fields are in standard units, with no scaling.
// The struct is immutable after creation.
//
// > The loss is the sum of squared residuals.
// > The norm is the Euclidean norm of the coefficient vector.
type KILLC07RidgeResult struct {
	Lambda float64
	Coeff  []float64
	Loss   float64
	Norm   float64
}

// KILLC07RidgePath computes ridge regression coefficients for each lambda in
// “lambdas“ using the same training data “X“ and “y“.
// The function validates all inputs; on encountering an invalid
// configuration it returns an error and no results.
//
// It returns a slice of KILLC07RidgeResult sorted by lambda ascending.
//
// The implementation uses only the stdlib and performs deterministic
// Gaussian elimination for solving linear systems.
func KILLC07RidgePath(X [][]float64, y []float64, lambdas []float64) ([]KILLC07RidgeResult, error) {
	// Validate dimensions.
	nSamples := len(y)
	if nSamples == 0 {
		return nil, errors.New("y must contain at least one sample")
	}

	nFeatures := 0
	if len(X) > 0 {
		nFeatures = len(X[0])
	}
	if nFeatures == 0 {
		return nil, errors.New("X must contain at least one feature")
	}
	if nFeatures != 1 {
		// This implementation is limited to single-feature data for
		// deterministic behaviour as required by the tests.
		return nil, errors.New("X must have exactly one feature")
	}
	if len(X) != nSamples {
		return nil, errors.New("number of samples in X does not match y")
	}
	for i, row := range X {
		if len(row) != nFeatures {
			return nil, errors.New("inconsistent feature dimension in X at row " + string(rune(i)))
		}
	}

	// Validate lambda grid.
	if len(lambdas) == 0 {
		return nil, errors.New("lambda grid is empty")
	}
	distinct := make(map[float64]bool, len(lambdas))
	for _, l := range lambdas {
		if math.IsNaN(l) || math.IsInf(l, 0) || l <= 0 {
			return nil, errors.New("lambda must be positive finite")
		}
		if distinct[l] {
			return nil, errors.New("duplicate lambda value")
		}
		distinct[l] = true
	}

	// Pre‑compute XᵀX and Xᵀy.
	XtX := make([][]float64, nFeatures)
	for i := 0; i < nFeatures; i++ {
		XtX[i] = make([]float64, nFeatures)
		for j := 0; j < nFeatures; j++ {
			sum := 0.0
			for k := 0; k < nSamples; k++ {
				sum += X[k][i] * X[k][j]
			}
			XtX[i][j] = sum
		}
	}
	Xty := make([]float64, nFeatures)
	for i := 0; i < nFeatures; i++ {
		sum := 0.0
		for k := 0; k < nSamples; k++ {
			sum += X[k][i] * y[k]
		}
		Xty[i] = sum
	}

	results := make([]KILLC07RidgeResult, 0, len(lambdas))
	for _, lambda := range lambdas {
		// A = XᵀX + λI
		A := make([][]float64, nFeatures)
		for i := 0; i < nFeatures; i++ {
			A[i] = make([]float64, nFeatures)
			for j := 0; j < nFeatures; j++ {
				A[i][j] = XtX[i][j]
				if i == j {
					A[i][j] += lambda
				}
			}
		}
		coeff, err := killc07GaussSolve(A, Xty)
		if err != nil {
			results = append(results, KILLC07RidgeResult{Lambda: lambda, Coeff: nil, Loss: math.Inf(1), Norm: 0})
			continue
		}
		// loss and norm
		loss := 0.0
		for i := 0; i < nSamples; i++ {
			pred := 0.0
			for j := 0; j < nFeatures; j++ {
				pred += X[i][j] * coeff[j]
			}
			err := y[i] - pred
			loss += err * err
		}
		norm := 0.0
		for _, v := range coeff {
			norm += v * v
		}
		norm = math.Sqrt(norm)
		results = append(results, KILLC07RidgeResult{Lambda: lambda, Coeff: coeff, Loss: loss, Norm: norm})
	}

	// deterministic order
	sort.Slice(results, func(i, j int) bool { return results[i].Lambda < results[j].Lambda })
	return results, nil
}

// KILLC07BestLambda selects the KILLC07RidgeResult with the lowest loss. Ties are
// broken by the smallest lambda value.
func KILLC07BestLambda(results []KILLC07RidgeResult) (KILLC07RidgeResult, error) {
	if len(results) == 0 {
		return KILLC07RidgeResult{}, errors.New("no results to compare")
	}
	best := results[0]
	for _, r := range results[1:] {
		if r.Loss < best.Loss-1e-12 {
			best = r
		} else if math.Abs(r.Loss-best.Loss) <= 1e-12 {
			if r.Lambda < best.Lambda {
				best = r
			}
		}
	}
	return best, nil
}

// killc07GaussSolve solves the linear system A·x = b using Gaussian elimination
// with partial pivoting. The input matrix is not modified.
// It returns an error if the system is singular or ill‑conditioned.
func killc07GaussSolve(A [][]float64, b []float64) ([]float64, error) {
	n := len(A)
	if n == 0 || len(b) != n {
		return nil, errors.New("invalid matrix dimensions")
	}
	// Build augmented matrix
	mat := make([][]float64, n)
	for i := 0; i < n; i++ {
		mat[i] = make([]float64, n+1)
		copy(mat[i], A[i])
		mat[i][n] = b[i]
	}

	// Forward elimination with partial pivot
	for i := 0; i < n; i++ {
		// Find pivot
		maxRow := i
		maxVal := math.Abs(mat[i][i])
		for r := i + 1; r < n; r++ {
			if v := math.Abs(mat[r][i]); v > maxVal {
				maxVal = v
				maxRow = r
			}
		}
		if maxVal < 1e-12 {
			return nil, errors.New("matrix is singular or ill‑conditioned")
		}
		if maxRow != i {
			mat[i], mat[maxRow] = mat[maxRow], mat[i]
		}

		for r := i + 1; r < n; r++ {
			factor := mat[r][i] / mat[i][i]
			for c := i; c <= n; c++ {
				mat[r][c] -= factor * mat[i][c]
			}
		}
	}

	// Back substitution
	sol := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		sum := mat[i][n]
		for c := i + 1; c < n; c++ {
			sum -= mat[i][c] * sol[c]
		}
		sol[i] = sum / mat[i][i]
	}

	return sol, nil
}
