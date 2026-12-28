package strategy

import "time"

// Tick represents a market tick with price and volume.
// 
// Timestamp is included for ordering but is not used in the core logic.
// Author: Codex.

type Tick struct {
	Price     float64
	Volume    int64
	Timestamp time.Time
}

// State represents a qualitative stage in the Wyckoff absorption/distribution cycle.
// States transition based on price breakout relative to a base price and volume thresholds.
// Accumulation: baseline before a breakout.
// Breakout: detected when price moves above base price by a configured fraction, and volume is high.
// Distribution: after a breakout, if price reverses.
// The zero value represents an unknown/missing state.

type State int

const (
	StateUnknown State = iota
	StateAccumulation
	StateBreakout
	StateDistribution
)

const epsilon = 1e-9

// ProcessTicks runs a stateless scan over a slice of Tick, producing a slice of State corresponding to each tick.
// breakoutThreshold is expressed as a fraction (e.g., 0.1 for 10%).
// minVolume is a threshold required for a breakout to be considered.
func ProcessTicks(ticks []Tick, breakoutThreshold float64, minVolume int64) []State {
	states := make([]State, len(ticks))
	if len(ticks) == 0 {
		return states
	}

	basePrice := ticks[0].Price
	currentState := StateAccumulation
	breakoutHigh := 0.0

	for i, tick := range ticks {
		if currentState == StateAccumulation {
			if tick.Volume > minVolume {
				thresholdPrice := basePrice * (1.0 + breakoutThreshold)
				if tick.Price >= thresholdPrice-epsilon {
					currentState = StateBreakout
					breakoutHigh = tick.Price
					}
			}
		}

		if currentState == StateBreakout {
			if tick.Price < breakoutHigh {
				currentState = StateDistribution
			}
		}

		states[i] = currentState
	}

	return states
}

// String returns a human readable representation of the State.
func (s State) String() string {
	switch s {
	case StateAccumulation:
		return "Accumulation"
	case StateBreakout:
		return "Breakout"
	case StateDistribution:
		return "Distribution"
	default:
		return "Unknown"
	}
}
