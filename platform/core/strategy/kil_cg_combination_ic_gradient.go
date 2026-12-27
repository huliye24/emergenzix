package strategy

import (
	"errors"
	"math"
)

// KilCG04ICGradient computes the analytic gradient of the correlation objective
//
//	∇IC = r/sqrt(q) – (wᵀr)C w / q^(3/2),  where q = wᵀC w.
//
// All inputs must be non‑empty and have compatible dimensions. The matrix C is
// assumed to be square and symmetric; no validation of symmetry is performed.
// An error is returned if any dimension mismatch, if any element is NaN or
// Inf, or if q is non‑positive, which would make the gradient undefined.
func KILCG04KilCG04ICGradient(w, r []float64, C [][]float64) ([]float64, error) {
	n := len(w)
	if n == 0 {
		return nil, errors.New("w is empty")
	}
	if len(r) != n {
		return nil, errors.New("r length must match w")
	}
	if len(C) != n {
		return nil, errors.New("C must be square and match w length")
	}
	// Validate C row lengths
	for i := 0; i < n; i++ {
		if len(C[i]) != n {
			return nil, errors.New("C row length mismatch")
		}
	}

	// Compute Cw and q
	Cw := make([]float64, n)
	q := 0.0
	for i := 0; i < n; i++ {
		sum := 0.0
		for j := 0; j < n; j++ {
			val := C[i][j]
			if math.IsNaN(val) || math.IsInf(val, 0) {
				return nil, errors.New("non‑finite entry in C")
			}
			sum += val * w[j]
		}
		Cw[i] = sum
		q += w[i] * sum
	}

	if math.IsNaN(q) || math.IsInf(q, 0) || q <= 0 {
		return nil, errors.New("invalid q: non‑finite or non‑positive")
	}

	sqrtQ := math.Sqrt(q)
	sqrtQ3 := q * sqrtQ // q^(3/2)

	// r/sqrt(q)
	grad := make([]float64, n)
	for i := 0; i < n; i++ {
		val := r[i]
		if math.IsNaN(val) || math.IsInf(val, 0) {
			return nil, errors.New("non‑finite entry in r")
		}
		grad[i] = val / sqrtQ
	}

	// wᵀr
	wTr := 0.0
	for i := 0; i < n; i++ {
		wTr += w[i] * r[i]
	}

	if math.IsNaN(wTr) || math.IsInf(wTr, 0) {
		return nil, errors.New("non‑finite wᵀr")
	}

	scalar := wTr / sqrtQ3

	// Subtract scalar * (Cw)
	for i := 0; i < n; i++ {
		grad[i] -= scalar * Cw[i]
	}

	// Final sanity check: ensure finite
	for i := 0; i < n; i++ {
		v := grad[i]
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, errors.New("non‑finite gradient entry")
		}
	}

	return grad, nil
}
