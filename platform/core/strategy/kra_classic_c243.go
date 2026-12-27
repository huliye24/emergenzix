package strategy

// SubPeriodTrend evaluates the price trend direction between two consecutive windows.
// It requires a slice of prices with at least 2*window non-zero elements.
// The function returns "up" when the average price of the later window is
// higher than the earlier window by more than 1e-9, "down" when lower by
// more than 1e-9, otherwise "flat".
func SubPeriodTrend(prices []float64, window int) string {
	if window <= 0 {
		return "flat"
	}
	// Need at least two full windows
	if len(prices) < 2*window {
		return "flat"
	}
	// Compute averages for the two windows
	var sumPrev, sumNext float64
	for i := 0; i < window; i++ {
		sumPrev += prices[i]
	}
	sumPrev /= float64(window)
	for i := window; i < 2*window; i++ {
		sumNext += prices[i]
	}
	sumNext /= float64(window)
	// Compare
	const eps = 1e-9
	if sumNext > sumPrev*(1+eps) {
		return "up"
	}
	if sumNext < sumPrev*(1-eps) {
		return "down"
	}
	return "flat"
}

// HasStructuralBreak checks if any adjacent pair of windows in prices shows a
// trend reversal. It uses SubPeriodTrend internally and returns true as soon
// as a change in trend direction is detected.
func HasStructuralBreak(prices []float64, window int) bool {
	if window <= 0 {
		return false
	}
	// Need at least three windows to detect a reversal
	if len(prices) < 3*window {
		return false
	}
	prevTrend := SubPeriodTrend(prices[0:2*window], window)
	for i := 1; i*window < len(prices)-window; i++ {
		// windows start at i*window to i*window+window and next to next+window
		start := i * window
		sub := prices[start : start+2*window]
		curr := SubPeriodTrend(sub, window)
		if curr != prevTrend && curr != "flat" && prevTrend != "flat" {
			return true
		}
		prevTrend = curr
	}
	return false
}
