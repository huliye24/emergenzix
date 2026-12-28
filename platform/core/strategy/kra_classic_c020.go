package strategy

import (
	"errors"
	"fmt"
	"math"
)

// KRAClassicC020 implements a deterministic state switcher between a
// trend model and a mean‑reversion model. It is intentionally simple –
// the goal is to provide reproducible decision logic for offline
// diagnostics and unit tests.
// The implementation is lock‑step: the `Evaluate` method consumes a
// slice of prices and selects one of two output strings – "trend" or
// "mr".
//
// The logic is
//   * compute the average slope over the most recent 5 ticks
//   * if slope >= TrendThreshold → "trend"
//   * otherwise fall back to a mean‑reversion check that compares the
//     most recent price to the last MeanReversionWindow points.  If the
//     price deviates from the window mean by more than 2×σ (standard
//     deviation) we still return "trend"; otherwise we return "mr".
//   * the method is purely deterministic and requires no external
//     resources.
//
// Parameters validation is performed in `NewKRAClassicC020`.
//
// This file is intentionally lightweight – the trade‑off between
// readability and over‑engineering keeps the unit tests fast and
// understandable.

type T900x330KRAClassicC020 struct {
	// TrendThreshold is the minimum upward slope (price change per tick)
	// required for the trend state to be selected.
	TrendThreshold float64
	// MeanReversionWindow is the number of last observations used to
	// compute the datetime‑average when the model is in mean‑reversion mode.
	MeanReversionWindow int
}

// NewKRAClassicC020 validates parameters and returns a new instance.
func T900x330NewKRAClassicC020(trendThreshold float64, window int) (*T900x330KRAClassicC020, error) {
	if trendThreshold <= 0 {
		return nil, fmt.Errorf("trendThreshold must be > 0: %f", trendThreshold)
	}
	if window <= 1 {
		return nil, fmt.Errorf("mean reversion window must be > 1: %d", window)
	}
	return &T900x330KRAClassicC020{TrendThreshold: trendThreshold, MeanReversionWindow: window}, nil
}

// Evaluate examines the last N ticks in the price history and returns
// either the string "trend" or "mr" (mean‑reversion). The decision is
// based entirely on deterministic math – no randomness is involved.
func (k *T900x330KRAClassicC020) Evaluate(prices []float64) (string, error) {
	if len(prices) < 2 {
		return "", errors.New("at least two price points required")
	}

	// Compute slope over the recent 5 ticks (or over all if fewer). The
	// slope is simply the average change per tick.
	win := 5
	if len(prices) < win {
		win = len(prices)
	}
	last := prices[len(prices)-1]
	prev := prices[len(prices)-win]
	slope := (last - prev) / float64(win-1)

	if slope >= k.TrendThreshold {
		return "trend", nil
	}

	// Mean‑reversion fallback. Use the last MeanReversionWindow points
	// to compute a simple mean and 2×σ threshold.
	if k.MeanReversionWindow > 0 && k.MeanReversionWindow <= len(prices) {
		slice := prices[len(prices)-k.MeanReversionWindow:]
		var sum, sumSq float64
		for _, v := range slice {
			sum += v
			sumSq += v * v
		}
		mean := sum / float64(k.MeanReversionWindow)
		variance := sumSq/float64(k.MeanReversionWindow) - mean*mean
		sigma := math.Sqrt(variance)
		if sigma > 0 && math.Abs(prices[len(prices)-1]-mean) > 2*sigma+1e-9 {
			return "trend", nil
		}
	}
	return "mr", nil
}

// End of file
