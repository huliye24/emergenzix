package strategy

// StrongAssetDecay evaluates a series of price points and determines if a
// previously strong asset has lost its relative advantage based on a simple
// decay rule.
//
// The rule operates on the last `lookback` periods, checking the maximum
// price within that window and comparing it to the latest price.
//
// If the relative decline `(peak-last)/peak` is greater than or equal to
// `threshold`, the asset is considered to have decayed.
//
// The function returns false if:
//   * lookback <= 0
//   * there are not enough data points (len(prices) < lookback)
//   * the peak price is zero (to avoid division by zero)
func StrongAssetDecay(prices []float64, lookback int, threshold float64) bool {
	if lookback <= 0 || len(prices) < lookback {
		return false
	}
	// Determine the start index of the look‑back window.
	startIdx := len(prices) - lookback
	peak := prices[startIdx]
	for i := startIdx + 1; i < len(prices); i++ {
		if prices[i] > peak {
			peak = prices[i]
		}
	}
	if peak == 0 {
		return false
	}
	last := prices[len(prices)-1]
	decline := (peak - last) / peak
	return decline >= threshold
}
