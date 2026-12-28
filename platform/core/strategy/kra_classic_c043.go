package strategy

// KRAClassicC043 implements a simple PEAD (price earnings announcement drift)
// heuristic. The strategy is intentionally deterministic and does not
// depend on any external state so it can be executed in an offline
// test environment.
//
// The CalculatePEAD function returns the average percentage change between
// the first two prices in the series. A slice with fewer than two values
// yields a drift of 0.
//
// Example:
//   avg := CalculatePEAD([]float64{100, 110, 115}) // 0.10 (10%)
//
// The choice of return value 0 for insufficient data follows the
// convention used in many of the repository's other simple
// statistical helpers.

import "math"

// CalculatePEAD returns the percentage change from the first to the second
// element of the provided price slice. The result is expressed as a
// decimal (e.g., 0.05 for 5%). If the slice contains fewer than two
// elements or the first price is zero, 0 is returned.
func T900x356CalculatePEAD(prices []float64) float64 {
	if len(prices) < 2 {
		return 0
	}
	first := prices[0]
	if math.Abs(first) < 1e-12 {
		return 0
	}
	return (prices[1] - first) / first
}
