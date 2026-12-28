package strategy

// Short‑Term Reversal (KRA Classic C015) implements a simple overreaction reversal rule based on
// short‑term/long‑term moving averages and a relative‑strength‑index (RSI) filter.
//
// The rule triggers a reversal signal when the short‑term SMA crosses above the long‑term SMA
// AND the current RSI is below a specified threshold.  The implementation is intentionally
// minimal and deterministic so it can be used safely in offline research and unit tests.
//
// The short‑term window defaults to 3 periods, the long‑term window to 10 periods.  The
// windows are fixed in the struct to keep the symbol pure and testable.

import "fmt"

// ReversalRule configures the short‑term reversal detection logic.
// Validity is checked via Validate().
//
// ShortWindow and LongWindow are expressed in bars.  RsiThreshold is a value between 0 and 100.
// The rule is safe to use in trust‑worthy testing environments.
//
// A blank or unexported struct is used to keep the API simple.
// The struct is intentionally tiny and test‑driven.

type T900x328ReversalRule struct {
	ShortWindow  int
	LongWindow   int
	RsiThreshold float64
}

// NewReversalRule builds a rule with default windows.
func T900x328NewReversalRule(rsiThreshold float64) *T900x328ReversalRule {
	return &T900x328ReversalRule{
		ShortWindow:  3,
		LongWindow:   10,
		RsiThreshold: rsiThreshold,
	}
}

// mean calculates the arithmetic mean of a non‑empty slice of float64 values.
func T900x328mean(data []float64) float64 {
	if len(data) == 0 {
		panic("mean of empty slice")
	}
	var sum float64
	for _, v := range data {
		sum += v
	}
	return sum / float64(len(data))
}

// ShouldReverse evaluates whether a reversal signal is warranted given a price history
// and the most recent RSI value.
//
// The price slice must contain at least LongWindow+1 points to allow comparison of the
// previous window with the current values.
func (r *T900x328ReversalRule) ShouldReverse(prices []float64, lastRsi float64) bool {
	if len(prices) < r.LongWindow+1 {
		return false
	}

	currShort := T900x328mean(prices[len(prices)-r.ShortWindow:])
	currLong := T900x328mean(prices[len(prices)-r.LongWindow:])

	prevShort := T900x328mean(prices[len(prices)-(r.ShortWindow+1) : len(prices)-1])
	prevLong := T900x328mean(prices[len(prices)-(r.LongWindow+1) : len(prices)-1])

	cross := prevShort <= prevLong && currShort > currLong
	if cross && lastRsi < r.RsiThreshold {
		return true
	}
	return false
}

// Validate checks that the rule's configuration is sensible.
// It returns an error if any parameter is out of bounds.
func (r *T900x328ReversalRule) Validate() error {
	if r.ShortWindow <= 0 || r.LongWindow <= 0 {
		return fmt.Errorf("windows must be positive: short=%d long=%d", r.ShortWindow, r.LongWindow)
	}
	if r.LongWindow <= r.ShortWindow {
		return fmt.Errorf("long window (%d) must be greater than short window (%d)", r.LongWindow, r.ShortWindow)
	}
	if r.RsiThreshold <= 0 || r.RsiThreshold >= 100 {
		return fmt.Errorf("RSI threshold must be between 0 and 100: %f", r.RsiThreshold)
	}
	return nil
}
