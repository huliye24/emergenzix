package historical

import (
	"errors"
	"math"
)

// CalibrationResult holds the result of a simple linear regression between
// observed values and predicted values.
// All values are in the units supplied by the caller.
// Count is the number of samples used.
// Slope is the regression slope (representing scale factor).
// Intercept is the regression offset.
// The struct is exported so tests can inspect the fields directly.
// The result is deterministic and does not modify the input slices.
// It performs minimal validation – it rejects empty inputs, unequal
// lengths, non‑finite values, or degenerate variance of predictions.
// For such inputs it returns an error.
// A caller SHOULD use the returned error to determine if the regression
// was viable.
type CalibrationResult struct {
	Count     int
	Slope     float64
	Intercept float64
}

// FitCalibration performs a descriptive linear regression (least squares)
// using the supplied predictions and observations.  It returns a
// CalibrationResult or an error if the inputs are invalid.
//
//   - predictions and observations must be non‑empty, of equal length and
//     contain only finite numbers.
//   - if the variance of predictions is zero (all predictions equal),
//     the function returns an error as a slope cannot be identified.
//   - the function is deterministic and never mutates its inputs.
func FitCalibration(predictions, observations []float64) (*CalibrationResult, error) {
	n := len(predictions)
	if n == 0 || len(observations) == 0 {
		return nil, errors.New("FitCalibration: empty input")
	}
	if n != len(observations) {
		return nil, errors.New("FitCalibration: mismatched slice lengths")
	}
	// Validate finiteness.
	for i := 0; i < n; i++ {
		if math.IsNaN(predictions[i]) || math.IsInf(predictions[i], 0) {
			return nil, errors.New("FitCalibration: non‑finite prediction")
		}
		if math.IsNaN(observations[i]) || math.IsInf(observations[i], 0) {
			return nil, errors.New("FitCalibration: non‑finite observation")
		}
	}

	// Compute means.
	var sumX, sumY float64
	for i := 0; i < n; i++ {
		sumX += predictions[i]
		sumY += observations[i]
	}
	meanX := sumX / float64(n)
	meanY := sumY / float64(n)

	// Compute covariance and variance.
	var varX, covXY float64
	for i := 0; i < n; i++ {
		dx := predictions[i] - meanX
		dy := observations[i] - meanY
		varX += dx * dx
		covXY += dx * dy
	}

	if varX == 0 {
		return nil, errors.New("FitCalibration: zero variance in predictions")
	}
	slope := covXY / varX
	intercept := meanY - slope*meanX

	return &CalibrationResult{Count: n, Slope: slope, Intercept: intercept}, nil
}
