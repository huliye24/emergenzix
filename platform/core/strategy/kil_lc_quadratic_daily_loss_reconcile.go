package strategy

import (
	"errors"
	"math"
	"strconv"
)

// QuadraticLoss computes the loss nL(w) = wᵀCw − 2wᵀr + q where
//
//	w – weights vector
//	C – square matrix of same length as w; C is assumed symmetric but symmetry
//	     is not enforced. Values are indexed as C[i][j].
//	r – target vector of length len(w)
//	q – scalar constant
//
// The function validates dimensions and returns an error for malformed inputs
// or if arithmetic produces NaN or ±Inf.
func KILLC02QuadraticLoss(weights []float64, C [][]float64, r []float64, q float64) (float64, error) {
	n := len(weights)
	if n == 0 {
		return 0, errors.New("empty weight vector")
	}
	if len(r) != n {
		return 0, errors.New("length of target vector must match weight vector")
	}
	if len(C) != n {
		return 0, errors.New("C matrix row count must match weight vector length")
	}
	for i, row := range C {
		if len(row) != n {
			return 0, errors.New("C matrix column count mismatch at row " + strconv.Itoa(i))
		}
	}

	var wTc float64
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			wTc += weights[i] * C[i][j] * weights[j]
		}
	}

	var wTr float64
	for i := 0; i < n; i++ {
		wTr += weights[i] * r[i]
	}

	loss := wTc - 2*wTr + q

	if math.IsNaN(loss) || math.IsInf(loss, 0) {
		return 0, errors.New("computed loss is not finite")
	}

	return loss, nil
}

// ResidualSumSquared computes the sum of squared residuals for prediction
// vector y = C*w versus target r. That is Σ_i (y_i - r_i)^2.
func KILLC02ResidualSumSquared(weights []float64, C [][]float64, r []float64) (float64, error) {
	n := len(weights)
	if n == 0 {
		return 0, errors.New("empty weight vector")
	}
	if len(r) != n {
		return 0, errors.New("length of target vector must match weight vector")
	}
	if len(C) != n {
		return 0, errors.New("C matrix row count must match weight vector length")
	}
	for i, row := range C {
		if len(row) != n {
			return 0, errors.New("C matrix column count mismatch at row " + strconv.Itoa(i))
		}
	}

	// Compute y = C * w
	y := make([]float64, n)
	for i := 0; i < n; i++ {
		var sum float64
		for j := 0; j < n; j++ {
			sum += C[i][j] * weights[j]
		}
		y[i] = sum
	}

	var ssq float64
	for i := 0; i < n; i++ {
		rest := y[i] - r[i]
		ssq += rest * rest
	}

	if math.IsNaN(ssq) || math.IsInf(ssq, 0) {
		return 0, errors.New("sum of squared residuals is not finite")
	}

	return ssq, nil
}

// RowWiseIdentity generates an identity matrix of size n.
func KILLC02RowWiseIdentity(n int) [][]float64 {
	mat := make([][]float64, n)
	for i := 0; i < n; i++ {
		row := make([]float64, n)
		row[i] = 1.0
		mat[i] = row
	}
	return mat
}
