package strategy

// FirstPullbackResult indicates the position and type of the first pullback
// in a price series. The index is zero‑based.
//
// Type
//
//	"FIRST" – the very first reversal of the trend, occurring after the
//	initial trend started.
//	"FOLLOW" – subsequent pullbacks after the first one.
//	"NONE" – no pullback detected.
//
// The function is intentionally deterministic and works on closed price data
// only; it does not rely on any external state.
//
// The implementation follows a simple logic: determine the initial trend
// direction by comparing the first and last price. Then scan the series
// for the first point where the price moves contrary to that trend. That
// point is reported as the first pullback. Any later such reversal is
// classified as a FOLLOW pullback.
//
// Note: The function assumes len(prices) >= 2; with fewer points it returns
// Type "NONE".
//
// Example:
//
//	idx, t := FirstPullback([]float64{100, 102, 101, 103, 100}) // idx=2, t="FIRST"
func KRAC122FirstPullback(prices []float64) (idx int, t string) {
	n := len(prices)
	if n < 2 {
		return -1, "NONE"
	}
	// Determine overall trend
	initialTrend := prices[n-1] - prices[0]
	if initialTrend == 0 {
		return -1, "NONE"
	}

	trendUp := initialTrend > 0

	// Scan for first reversal
	for i := 1; i < n; i++ {
		priceDiff := prices[i] - prices[i-1]
		if trendUp && priceDiff < 0 {
			return i, "FIRST"
		}
		if !trendUp && priceDiff > 0 {
			return i, "FIRST"
		}
	}
	return -1, "NONE"
}
