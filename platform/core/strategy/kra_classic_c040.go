package strategy

import (
	"errors"
	"math"
)

// KRAClassicC040 represents a simple volatility risk premium model.
// It provides helpers to compute the realized volatility of a price series
// and to compare it against a user‑supplied implied volatility figure.
// The struct holds the implied volatility; it acts like a parameter for
// a single‑run analysis.
//
// This implementation is intentionally lightweight to support deterministic
// offline tests; it does not persist state beyond the lifetime of the object.

type T900x350KRAClassicC040 struct {
	ImpliedVol float64
}

// RealizedVol computes the standard deviation of logged price returns.
// It returns an error if less than two prices are provided or if any
// price is non‑positive (logarithm undefined).
func (k *T900x350KRAClassicC040) RealizedVol(prices []float64) (float64, error) {
	n := len(prices)
	if n < 2 {
		return 0, errors.New("at least two price points required")
	}
	// compute log returns
	returns := make([]float64, n-1)
	for i := 1; i < n; i++ {
		prev := prices[i-1]
		curr := prices[i]
		if prev <= 0 || curr <= 0 {
			return 0, errors.New("price must be positive")
		}
		returns[i-1] = math.Log(curr / prev)
	}
	// mean of returns
	mean := 0.0
	for _, r := range returns {
		mean += r
	}
	mean /= float64(len(returns))
	// variance
	varSum := 0.0
	for _, r := range returns {
		varSum += (r - mean) * (r - mean)
	}
	varVal := varSum / float64(len(returns))
	return math.Sqrt(varVal), nil
}

// Premium returns the difference between realized volatility and the stored
// implied volatility. It performs no further validation.
func (k *T900x350KRAClassicC040) Premium(prices []float64) (float64, error) {
	real, err := k.RealizedVol(prices)
	if err != nil {
		return 0, err
	}
	return real - k.ImpliedVol, nil
}

// Implied returns the configured implied volatility value.
func (k *T900x350KRAClassicC040) Implied() float64 {
	return k.ImpliedVol
}
