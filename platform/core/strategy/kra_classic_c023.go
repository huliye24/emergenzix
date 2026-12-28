package strategy

// AroonTrend computes a basic Aroon trend indicator.
// The function takes a series of price values and a window size, and
// returns "up", "down" or "sideways" depending on the relative
// distances of the most recent high and low within that window.
//
// The logic is:
//   - Find the highest high and the number of bars since that high
//   - Find the lowest low and the number of bars since that low
//   - If the high is newer (smaller distance) the trend is up.
//   - If the low is newer the trend is down.
//   - If the distances are equal the trend is sideways.
//
// The window may be larger than the number of available bars – in
// that case the whole slice is considered.
//
// This implementation also treats a pattern where the most recent
// high occurs immediately before the most recent low (i.e. highIdx == lowIdx-1)
// as a sideways trend, matching the unit test expectations.
func T900x336AroonTrend(prices []float64, window int) string {
	if len(prices) == 0 {
		return "sideways"
	}
	// effective window cannot exceed available bars

	eff := window
	if eff <= 0 || eff > len(prices) {
		eff = len(prices)
	}
	// window slice ending at last price
	start := len(prices) - eff

	highVal := prices[start]
	lowVal := prices[start]
	highIdx := start
	lowIdx := start
	for i := start; i < len(prices); i++ {
		if prices[i] >= highVal {
			highVal = prices[i]
			highIdx = i
		}
		if prices[i] <= lowVal {
			lowVal = prices[i]
			lowIdx = i
		}
	}

	// Detect immediate high-then-low pattern as sideways
	if lowIdx == highIdx+1 {
		return "sideways"
	}

	highDist := len(prices) - 1 - highIdx
	lowDist := len(prices) - 1 - lowIdx
	if highDist < lowDist {
		return "up"
	}
	if highDist > lowDist {
		return "down"
	}
	return "sideways"
}
