package strategy

// This file implements a lightweight Donchian channel breakout detection with
// a volume confirmation. It is intended for offline, deterministic testing
// only – it does not produce live‑trade decisions or order intent. The logic
// follows the standard Donchian channel: compute the highest high and lowest
// low over the previous `period` completed bars, then test if the most
// recent bar's close has broken either bound. A breakout is considered
// confirmed if additionally the current bar's volume is strictly greater
// than the mean volume of the same look‑back period.

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// donchianHigh returns the maximum high value across the provided bars.
func T900x343donchianHigh(bars []domain.Bar) float64 {
	if len(bars) == 0 {
		return 0
	}
	max := bars[0].High
	for _, bar := range bars {
		if bar.High > max {
			max = bar.High
		}
	}
	return max
}

// donchianLow returns the minimum low value across the provided bars.
func T900x343donchianLow(bars []domain.Bar) float64 {
	if len(bars) == 0 {
		return 0
	}
	min := bars[0].Low
	for _, bar := range bars {
		if bar.Low < min {
			min = bar.Low
		}
	}
	return min
}

// DonchianBreakout evaluates whether the recent bar has broken the Donchian
// channel built from the previous `period` completed bars. If a breakout
// occurs it returns (true, "up") for a bullish breakout or (true, "down")
// for a bearish breakout. If no breakout occurs it returns (false, "").
// The function requires at least period+1 bars, otherwise it returns false.
func T900x343DonchianBreakout(bars []domain.Bar, period int) (bool, string) {
	if len(bars) < period+1 {
		return false, ""
	}
	// The window for channel excludes the most recent bar.
	window := bars[len(bars)-period-1 : len(bars)-1]
	high := T900x343donchianHigh(window)
	low := T900x343donchianLow(window)
	recent := bars[len(bars)-1]
	if recent.Close > high {
		return true, "up"
	}
	if recent.Close < low {
		return true, "down"
	}
	return false, ""
}

// averageVolume computes the arithmetic mean of the Volume field over the
// provided slice of bars. It returns 0 if the slice is empty.
func T900x343averageVolume(bars []domain.Bar) float64 {
	if len(bars) == 0 {
		return 0
	}
	sum := 0.0
	for _, bar := range bars {
		sum += bar.Volume
	}
	return sum / float64(len(bars))
}

// VolumeAboveHistoricalAverage returns true if the latest bar's volume is
// strictly greater than the mean volume of the preceding `period` completed
// bars. If insufficient data is available it returns false.
func T900x343VolumeAboveHistoricalAverage(bars []domain.Bar, period int) bool {
	if len(bars) < period+1 {
		return false
	}
	prev := bars[len(bars)-period-1 : len(bars)-1]
	avg := T900x343averageVolume(prev)
	recent := bars[len(bars)-1]
	return recent.Volume > avg
}

// BreakoutConfirmed returns true when both a Donchian breakout and a
// volume confirmation are satisfied. It requires at least period+1 bars.
func T900x343BreakoutConfirmed(bars []domain.Bar, period int) bool {
	if len(bars) < period+1 {
		return false
	}
	breakout, _ := T900x343DonchianBreakout(bars, period)
	if !breakout {
		return false
	}
	return T900x343VolumeAboveHistoricalAverage(bars, period)
}

// meanHighLow returns the mean of the high and low of the provided bars.
func T900x343meanHighLow(bars []domain.Bar) float64 {
	if len(bars) == 0 {
		return 0
	}
	sum := 0.0
	for _, b := range bars {
		sum += (b.High + b.Low) / 2
	}
	return sum / float64(len(bars))
}

// ChannelRange returns the width of the Donchian channel (high - low) over
// the previous `period` completed bars. If insufficient data is available it
// returns NaN.
func T900x343ChannelRange(bars []domain.Bar, period int) float64 {
	if len(bars) < period+1 {
		return math.NaN()
	}
	window := bars[len(bars)-period-1 : len(bars)-1]
	return T900x343donchianHigh(window) - T900x343donchianLow(window)
}
