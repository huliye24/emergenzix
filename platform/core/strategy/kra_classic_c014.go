package strategy

import "time"

// Bar represents a market bar with OHLC data used by the strategy.
// It matches the struct defined in tests, encapsulating time and price points.
type T900x327Bar struct {
	Time  time.Time
	Open  float64
	High  float64
	Low   float64
	Close float64
}

// KraClassicC014 implements an Opening‑Range‑Breakout strategy.
// The strategy looks back over the previous `length` bars to
// determine the high and low range. A breakout occurs when
// the latest bar closes beyond this range by at least `gap`.
//
// The design mirrors typical breakout logic in research
// notebooks but is expressed purely using the Go standard
// library to avoid external dependencies.

// KraClassicC014 holds the configuration.
// It does not maintain state between calls; all decisions are
// based on the supplied bar data slice.
//
// length must be > 0; gap may be zero.
//
// Example usage:
//   s := NewKraClassicC014(3, 5.0)
//   if s.BreakoutSignal(bars) { … }

type T900x327KraClassicC014 struct {
	length int
	gap    float64
}

// NewKraClassicC014 returns a new strategy instance.
func T900x327NewKraClassicC014(length int, gap float64) *T900x327KraClassicC014 {
	return &T900x327KraClassicC014{length: length, gap: gap}
}

// BreakoutSignal evaluates if the latest bar closes outside the
// opening‑range adjusted by the gap. The routine expects that the
// `bars` slice contains at least `length+1` elements; otherwise
// it returns false.
func (s *T900x327KraClassicC014) BreakoutSignal(bars []T900x327Bar) bool {
	n := len(bars)
	if n < s.length+1 || s.length <= 0 {
		return false
	}

	// Determine range from the last `length` bars prior to the newest bar.
	start := n - 1 - s.length
	end := n - 1 // excluded; last bar is at index n-1

	maxHigh := T900x327barMaxHigh(bars[start:end])
	minLow := T900x327barMinLow(bars[start:end])

	latest := bars[n-1]
	if latest.Close >= maxHigh+s.gap {
		return true
	}
	if latest.Close <= minLow-s.gap {
		return true
	}
	return false
}

// barMaxHigh returns the maximum High among a slice of bars.
func T900x327barMaxHigh(bars []T900x327Bar) float64 {
	if len(bars) == 0 {
		return 0
	}
	max := bars[0].High
	for _, b := range bars[1:] {
		if b.High > max {
			max = b.High
		}
	}
	return max
}

// barMinLow returns the minimum Low among a slice of bars.
func T900x327barMinLow(bars []T900x327Bar) float64 {
	if len(bars) == 0 {
		return 0
	}
	min := bars[0].Low
	for _, b := range bars[1:] {
		if b.Low < min {
			min = b.Low
		}
	}
	return min
}
