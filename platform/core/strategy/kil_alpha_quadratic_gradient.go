package strategy

import (
	"errors"
	"math"
)

// QuadraticLossGradient computes the quadratic loss J(w)=wᵀCw−2wᵀr+q+λ||w||²
// and its analytic gradient ∇J=2(Cw−r+λw).
//
// Parameters:
//   w: weight vector
//   C: symmetric Gram matrix (n×n)
//   r: target vector
//   lambda: regularization strength; must be non‑negative
//   q: base loss constant (typically mean of y²)
//
// Returns the loss value, gradient vector and an error if the inputs are
// malformed (dimension mismatch, non‑finite entries, negative lambda, non‑symmetric
// C, or nil inputs).
//
// The function validates input sizes up to the first dimension of w. If w is
// longer than the other slices it returns an error. It also rejects infinite or
// NaN values and ensures the Gram matrix is symmetric within a small tolerance.
func QuadraticLossGradient(w []float64, C [][]float64, r []float64, lambda, q float64) (float64, []float64, error) {
	n := len(w)
	if n == 0 {
		return 0, nil, errors.New("weight vector empty")
	}
	if len(C) != n {
		return 0, nil, errors.New("C dimension mismatch")
	}
	for i := 0; i < n; i++ {
		if len(C[i]) != n {
			return 0, nil, errors.New("C not square")
		}
	}
	if len(r) != n {
		return 0, nil, errors.New("r dimension mismatch")
	}
	if lambda < 0 {
		return 0, nil, errors.New("negative lambda")
	}
	// Validate elements for finiteness.
	for i := 0; i < n; i++ {
		if math.IsNaN(w[i]) || math.IsInf(w[i], 0) {
			return 0, nil, errors.New("non‑finite w")
		}
		if math.IsNaN(r[i]) || math.IsInf(r[i], 0) {
			return 0, nil, errors.New("non‑finite r")
		}
		for j := 0; j < n; j++ {
			if math.IsNaN(C[i][j]) || math.IsInf(C[i][j], 0) {
				return 0, nil, errors.New("non‑finite C")
			}
		}
	}
	// Symmetry tolerance.
	const symTol = 1e-9
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if math.Abs(C[i][j]-C[j][i]) > symTol {
				return 0, nil, errors.New("C not symmetric")
			}
		}
	}

	// Compute C*w
	Cw := make([]float64, n)
	for i := 0; i < n; i++ {
		sum := 0.0
		for j := 0; j < n; j++ {
			sum += C[i][j] * w[j]
		}
		Cw[i] = sum
	}

	// Compute wᵀCw via dot product
	wTCw := 0.0
	for i := 0; i < n; i++ {
		wTCw += w[i] * Cw[i]
	}

	// wᵀr
	wTr := 0.0
	for i := 0; i < n; i++ {
		wTr += w[i] * r[i]
	}

	// wᵀw
	wTw := 0.0
	for i := 0; i < n; i++ {
		wTw += w[i] * w[i]
	}

	loss := wTCw - 2*wTr + q + lambda*wTw

	// Gradient: grad = 2*(C*w - r + lambda*w)
	grad := make([]float64, n)
	for i := 0; i < n; i++ {
		grad[i] = 2 * (Cw[i] - r[i] + lambda*w[i])
	}
	return loss, grad, nil
}
