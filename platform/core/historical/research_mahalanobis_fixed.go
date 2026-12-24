package historical

import (
	"errors"
	"math"
)

// MahalanobisDistance computes the Mahalanobis distance of observation x
// relative to a mean and a lower-triangular Cholesky factor L.
// It validates input dimensions and properties, performs a forward solve
// L * z = x - mean, then returns sqrt(sum(z_i^2)).
func MahalanobisDistance(mean, x []float64, l [][]float64) (float64, error) {
	const maxDim = 64
	const minDiag = 1e-12

	d := len(mean)
	if d == 0 || d > maxDim {
		return 0, errors.New("invalid dimensionality")
	}
	if len(x) != d {
		return 0, errors.New("observation dimension mismatch")
	}
	if len(l) != d {
		return 0, errors.New("L matrix height mismatch")
	}
	for i := 0; i < d; i++ {
		if len(l[i]) != d {
			return 0, errors.New("L matrix row length mismatch")
		}
		for j := 0; j < d; j++ {
			val := l[i][j]
			if math.IsNaN(val) || math.IsInf(val, 0) {
				return 0, errors.New("L contains nonfinite values")
			}
		}
	}

	for i := 0; i < d; i++ {
		if l[i][i] <= 0 || l[i][i] <= minDiag {
			return 0, errors.New("L diagonal elements must be positive and >= floor")
		}
		for j := i + 1; j < d; j++ {
			if l[i][j] != 0 {
				return 0, errors.New("L upper triangular entries nonzero")
			}
		}
	}

	diff := make([]float64, d)
	for i := 0; i < d; i++ {
		val := x[i] - mean[i]
		if math.IsNaN(val) || math.IsInf(val, 0) {
			return 0, errors.New("observation or mean contains nonfinite values")
		}
		diff[i] = val
	}

	z := make([]float64, d)
	for i := 0; i < d; i++ {
		sum := diff[i]
		for j := 0; j < i; j++ {
			sum -= l[i][j] * z[j]
		}
		z[i] = sum / l[i][i]
		if math.IsNaN(z[i]) || math.IsInf(z[i], 0) {
			return 0, errors.New("forward solve produced nonfinite result")
		}
	}

	sq := 0.0
	for i := 0; i < d; i++ {
		sq += z[i] * z[i]
	}
	if math.IsNaN(sq) || math.IsInf(sq, 0) {
		return 0, errors.New("distance calculation overflow")
	}
	return math.Sqrt(sq), nil
}

// FrozenMahalanobis validates a training-only factor and a declared diagonal floor.
func FrozenMahalanobis(trainingID string, floor float64, mean, x []float64, l [][]float64) (distance, squared float64, err error) {
	if trainingID == "" || !(floor >= 1e-12) || len(l) > 64 {
		return 0, 0, errors.New("training origin or floor")
	}
	for i, row := range l {
		if len(row) <= i || row[i] <= floor {
			return 0, 0, errors.New("singular training factor")
		}
	}
	d, e := MahalanobisDistance(mean, x, l)
	if e != nil || math.IsInf(d*d, 0) {
		return 0, 0, errors.New("invalid distance")
	}
	return d, d * d, nil
}
