package strategy

import (
	"fmt"
	"math"
)

// ProbabilityRegression computes the probability that a price will regress back towards
// a given baseline, given its current deviation and the historical volatility of the
// instrument. The method assumes normally distributed future price changes. The
// result is a value in the range [0,1].
//
// price: the current observed price.
// baseline: the reference price (e.g., mean of a recent time window).
// volatility: the historical standard deviation of price changes. Must be > 0.
//
// The calculation normalizes the price deviation, d = (price - baseline)/volatility,
// and returns Φ(-d), the cumulative distribution function evaluated at -d. This
// represents the probability that a future price movement will bring the price
// down to or below the baseline.
//
// If volatility is non‑positive, an error is returned.
func ProbabilityRegression(price, baseline, volatility float64) (float64, error) {
	if volatility <= 0 {
		return 0, fmt.Errorf("volatility must be positive")
	}
	d := (price - baseline) / volatility
	// Φ(x) = 0.5 * (1 + erf(x / sqrt(2)))
	// probability price regresses back to baseline: Φ(-d)
	prob := 0.5 * (1 + math.Erf(-d/math.Sqrt2))
	if prob < 0 {
		prob = 0
	} else if prob > 1 {
		prob = 1
	}
	return prob, nil
}
