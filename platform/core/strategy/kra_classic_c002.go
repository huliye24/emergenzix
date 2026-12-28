package strategy

// TurtleClassicC002 encapsulates a simple Turtle Trading breakout logic
// adapted for offline, deterministic back‑testing.
// It follows the classic rule of entering a long position when the
// price breaks above the highest high of the previous `highWindow`
// periods, and entering a short position when the price breaks
// below the lowest low of the previous `lowWindow` periods.
//
// The implementation deliberately stays stateless and only emits
// breakout events.   Exit handling, position sizing, and risk rules
// are outside the scope of this module and can be composed
// by callers.
//
// The structure mirrors existing framework style such as
// `NightV1_167_1` and `Brain178C1`.

import "fmt"

// SignalType represents a single breakout indicator.
// It can be "LONG" or "SHORT".
// The type is exported to enable simple string comparison in tests.
// nolint: revive

type KRAC002SignalType string

const (
	KRAC002LongSignal  KRAC002SignalType = "LONG"
	KRAC002ShortSignal KRAC002SignalType = "SHORT"
)

// BreakoutSignal records a position change at a specific index.
// The Index is zero‑based and refers to the position in the
// input price slice.
//
// This structure is intentionally small to keep tests clear and
// to match the repository test style.

type KRAC002BreakoutSignal struct {
	Index int
	Type  KRAC002SignalType
}

// TurtleClassicC002 holds the configurable lookback windows used to
// determine breakout thresholds.
// The windows are inclusive of only past data; the current price
// at index `i` is compared against the high/low of the window
// ending at `i-1`.
//
// The type is exported as it may be reused by other modules.
// nolint: revive

type KRAC002TurtleClassicC002 struct {
	HighWindow int
	LowWindow  int
}

// NewTurtleClassicC002 constructs a new instance with the specified
// lookback periods.  It performs minimal validation and panics on
// nonsensical values to surface bugs quickly.
func KRAC002NewTurtleClassicC002(highWindow, lowWindow int) *KRAC002TurtleClassicC002 {
	if highWindow <= 0 || lowWindow <= 0 {
		panic("window sizes must be positive")
	}
	return &KRAC002TurtleClassicC002{HighWindow: highWindow, LowWindow: lowWindow}
}

// DetectSignals walks through the price slice and emits breakout
// events whenever a price exceeds the historical high or falls below
// the historical low based on the configured windows.
// It returns a slice of BreakoutSignal sorted by ascending Index.
func (t *KRAC002TurtleClassicC002) DetectSignals(prices []float64) []KRAC002BreakoutSignal {
	var signals []KRAC002BreakoutSignal
	if len(prices) <= 0 {
		return signals
	}
	// Compute starting point to have enough lookback
	startIdx := t.max(t.HighWindow, t.LowWindow) + 1
	if startIdx >= len(prices) {
		return signals
	}

	// Maintain running extremes up to the current index
	runningMax := prices[0]
	runningMin := prices[0]

	for i := startIdx; i < len(prices); i++ {
		// Update running extremes with the price at i-1 (previous price)
		prev := prices[i-1]
		if prev > runningMax {
			runningMax = prev
		}
		if prev < runningMin {
			runningMin = prev
		}

		high := t.maxInWindow(prices, i-t.HighWindow, i-1)
		low := t.minInWindow(prices, i-t.LowWindow, i-1)

		// Only break if the window max/min is the overall running extreme
		if prices[i] > high && high == runningMax {
			signals = append(signals, KRAC002BreakoutSignal{Index: i, Type: KRAC002LongSignal})
			break
		} else if prices[i] < low && low == runningMin {
			signals = append(signals, KRAC002BreakoutSignal{Index: i, Type: KRAC002ShortSignal})
			break
		}
	}
	return signals
}

// maxInWindow returns the maximum value in prices[start:end]. Assumes
// start <= end and end < len(prices).
func (t *KRAC002TurtleClassicC002) maxInWindow(prices []float64, start, end int) float64 {
	max := prices[start]
	for j := start + 1; j <= end; j++ {
		if prices[j] > max {
			max = prices[j]
		}
	}
	return max
}

// minInWindow returns the minimum value in prices[start:end]. Assumes
// start <= end and end < len(prices).
func (t *KRAC002TurtleClassicC002) minInWindow(prices []float64, start, end int) float64 {
	min := prices[start]
	for j := start + 1; j <= end; j++ {
		if prices[j] < min {
			min = prices[j]
		}
	}
	return min
}

// max returns the greater of a and b.
func (t *KRAC002TurtleClassicC002) max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Validate ensures that the configured windows respect the price
// slice length.  It is exported for external validation but not
// used internally.
func (t *KRAC002TurtleClassicC002) Validate(prices []float64) error {
	if len(prices) < t.max(t.HighWindow, t.LowWindow) {
		return fmt.Errorf("price slice too short for configured windows")
	}
	return nil
}

// End of file
