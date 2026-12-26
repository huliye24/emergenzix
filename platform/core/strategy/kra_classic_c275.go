package strategy

// C275 is a simple market‑adaptive strategy used for offline research.
// It analyzes the recent price history and decides on a signal:
//   1  – go long
//  -1  – short
//   0  – neutral/hold
// The decision is based on the ratio of a short‑term and a long‑term
// simple moving average.  A bullish trend is identified when the short
// average is sufficiently above the long average, and vice‑versa.
// This implementation is deterministic, uses only the standard library
// and is suitable for unit tests.
//
// The chosen parameters (window lengths and threshold) are intentionally
// modest to keep the strategy stable for synthetic data.

import "math"

// KraClassicC275Signal returns 1 for long, -1 for short, and 0 for neutral based on the
// price series provided.  It requires at least 20 price points; otherwise
// it returns 0.
func KraClassicC275Signal(price []float64) int {
	if len(price) < 20 {
		return 0
	}

	// window lengths
	const shortWindow = 5
	const longWindow = 20

	// compute short average
	shortSum := 0.0
	for i := len(price) - shortWindow; i < len(price); i++ {
		shortSum += price[i]
	}
	shortAvg := shortSum / float64(shortWindow)

	// compute long average
	longSum := 0.0
	for i := len(price) - longWindow; i < len(price); i++ {
		longSum += price[i]
	}
	longAvg := longSum / float64(longWindow)

	// avoid division by zero
	if math.Abs(longAvg) < 1e-12 {
		return 0
	}

	ratio := shortAvg / longAvg
	// thresholds are relative; 1% deviation from unity is considered
	// significant enough for a trade action.
	const threshold = 0.01
	switch {
	case ratio > 1+threshold:
		return 1
	case ratio < 1-threshold:
		return -1
	default:
		return 0
	}
}
