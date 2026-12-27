package strategy

import "math"

// DetectFalseBreakout identifies whether a given price series contains a false breakout reversal pattern.
// priceData must be an ordered slice of successive period closing prices.
// lookback specifies how many prior periods are considered to compute the previous high.
// breakoutThreshold is the fractional increase over the previous high that constitutes a breakout (e.g., 0.05 for 5%).
// reversalLookback sets how many periods after the breakout to look for a reversal below the previous high.
// If any such pattern is found, the function returns true.
func DetectFalseBreakout(priceData []float64, lookback int, breakoutThreshold float64, reversalLookback int) bool {
	if len(priceData) < lookback+2 {
		return false
	}
	// Precompute rolling maxima of lookback window
	maxVals := make([]float64, len(priceData))
	for i := 0; i < lookback; i++ {
		maxVals[i] = math.NaN()
	}
	for i := lookback; i < len(priceData); i++ {
		max := priceData[i-lookback]
		for j := i - lookback + 1; j < i; j++ {
			if priceData[j] > max {
				max = priceData[j]
			}
		}
		maxVals[i] = max
	}
	for i := lookback; i < len(priceData); i++ {
		prevHigh := maxVals[i]
		if math.IsNaN(prevHigh) {
			continue
		}
		breakoutLevel := prevHigh * (1 + breakoutThreshold)
		if priceData[i] > breakoutLevel {
			// breakout detected, check for reversal within reversalLookback periods
			maxRevIndex := i + reversalLookback
			if maxRevIndex > len(priceData)-1 {
				maxRevIndex = len(priceData) - 1
			}
			for j := i + 1; j <= maxRevIndex; j++ {
				if priceData[j] < prevHigh {
					return true
				}
			}
		}
	}
	return false
}
