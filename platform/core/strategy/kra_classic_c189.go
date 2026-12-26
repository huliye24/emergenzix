package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
)

// Mean calculates the arithmetic mean of a slice of float64 values.
func Mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range xs {
		sum += v
	}
	return sum / float64(len(xs))
}

// StdDev calculates the sample standard deviation of a slice of float64 values.
// It returns 0 if len(xs) <= 1.
func StdDev(xs []float64) float64 {
	n := len(xs)
	if n <= 1 {
		return 0
	}
	m := Mean(xs)
	sum := 0.0
	for _, v := range xs {
		d := v - m
		sum += d * d
	}
	return math.Sqrt(sum / float64(n-1))
}

// VolatilityStandardizedStop decides whether the most recent bar should trigger a stop based on
// the deviation of its close price from the mean of the previous `window` bars in terms of
// standard deviations. If fewer than window+1 bars are supplied, the function returns false.
// A positive `sigma` acts as a threshold; if the Z‑score exceeds it, a stop is triggered.
func VolatilityStandardizedStop(bars []domain.Bar, window int, sigma float64) bool {
	if len(bars) < window+1 || window <= 0 {
		return false
	}
	// Extract closing prices of the previous window bars.
	closeVals := make([]float64, 0, window)
	for i := len(bars) - window - 1; i < len(bars)-1; i++ {
		closeVals = append(closeVals, bars[i].Close)
	}
	mean := Mean(closeVals)
	std := StdDev(closeVals)
	if std == 0 {
		return false
	}
	currentClose := bars[len(bars)-1].Close
	z := (currentClose - mean) / std
	return z > sigma
}
