package strategy

import (
	"errors"
	"math"
)

const (
	KILLC03StatusOK      = "OK"
	KILLC03StatusInvalid = "INVALID"
	KILLC03MaxDim        = 256
	KILLC03MaxIter       = 1000
)

type KILLC03Input struct {
	C          [][]float64
	R          []float64
	Q          float64
	Lambda     float64
	W          []float64
	Lo         []float64
	Hi         []float64
	Iterations int
}

type KILLC03Result struct {
	Status      string
	W           []float64
	Objective   float64
	KKTResidual float64
	Iterations  int
}

func killc03Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func killc03Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// KILLC03CoordinateUpdate runs one bounded exact cyclic coordinate descent
// on w^T(C+lambda I)w - 2 r^T w + q with box constraints. It never mutates
// caller slices.
func KILLC03CoordinateUpdate(in KILLC03Input) (KILLC03Result, error) {
	out := KILLC03Result{Status: KILLC03StatusInvalid}
	n := len(in.C)
	if n == 0 || n > KILLC03MaxDim || len(in.R) != n || len(in.W) != n || len(in.Lo) != n || len(in.Hi) != n ||
		in.Iterations <= 0 || in.Iterations > KILLC03MaxIter || int64(in.Iterations)*int64(n)*int64(n) > 50_000_000 ||
		!killc03Finite(in.Lambda) || in.Lambda <= 0 || !killc03Finite(in.Q) {
		return out, errors.New("invalid bounds or dimensions")
	}
	A := make([][]float64, n)
	for i := 0; i < n; i++ {
		if len(in.C[i]) != n {
			return out, errors.New("matrix not square")
		}
		A[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			if !killc03Finite(in.C[i][j]) || math.Abs(in.C[i][j]-in.C[j][i]) > 1e-12*(1+math.Abs(in.C[i][j])) {
				return out, errors.New("non-finite or asymmetric C")
			}
			A[i][j] = in.C[i][j]
		}
		A[i][i] += in.Lambda
		if !killc03Finite(A[i][i]) || A[i][i] <= 0 {
			return out, errors.New("non-positive diagonal")
		}
	}
	for i := 0; i < n; i++ {
		if !killc03Finite(in.R[i]) || !killc03Finite(in.W[i]) || !killc03Finite(in.Lo[i]) || !killc03Finite(in.Hi[i]) ||
			in.Lo[i] > in.Hi[i] || in.W[i] < in.Lo[i] || in.W[i] > in.Hi[i] {
			return out, errors.New("invalid coefficient, weight or bound")
		}
	}
	w := append([]float64(nil), in.W...)
	objective := func(w []float64) (float64, error) {
		val := in.Q
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				val += w[i] * A[i][j] * w[j]
			}
			val -= 2 * in.R[i] * w[i]
			if !killc03Finite(val) {
				return 0, errors.New("objective overflow")
			}
		}
		return val, nil
	}
	prev, err := objective(w)
	if err != nil {
		return out, err
	}
	iters := 0
	for iter := 0; iter < in.Iterations; iter++ {
		changed := false
		for j := 0; j < n; j++ {
			sum := 0.0
			for i := 0; i < n; i++ {
				if i == j {
					continue
				}
				sum += A[j][i] * w[i]
			}
			candidate := (in.R[j] - sum) / A[j][j]
			if !killc03Finite(candidate) {
				return out, errors.New("coordinate overflow")
			}
			candidate = killc03Clamp(candidate, in.Lo[j], in.Hi[j])
			if math.Abs(candidate-w[j]) > 1e-15*(1+math.Abs(w[j])) {
				w[j] = candidate
				changed = true
			}
			cur, err := objective(w)
			if err != nil {
				return out, err
			}
			if cur > prev+1e-10*(1+math.Abs(prev)) {
				return out, errors.New("objective increased")
			}
			prev = cur
		}
		iters = iter + 1
		if !changed {
			break
		}
	}
	residual := 0.0
	for j := 0; j < n; j++ {
		grad := 0.0
		for i := 0; i < n; i++ {
			grad += A[j][i] * w[i]
		}
		grad = 2 * (grad - in.R[j])
		violation := math.Abs(grad)
		if w[j] <= in.Lo[j]+1e-12 {
			if grad >= 0 {
				violation = 0
			}
		} else if w[j] >= in.Hi[j]-1e-12 {
			if grad <= 0 {
				violation = 0
			}
		}
		if violation > residual {
			residual = violation
		}
	}
	out.Status = KILLC03StatusOK
	out.W = w
	out.Objective = prev
	out.KKTResidual = residual
	out.Iterations = iters
	return out, nil
}
