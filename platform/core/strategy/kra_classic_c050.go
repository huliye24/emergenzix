package strategy

import "time"

// KRAClassicC050 implements a simple jump event continuation/reversal detector.
// It records the most recent jump event time and, upon a reversal event, checks if
// it occurs within a configured time window. The detector is stateless except for
// the last jump timestamp.
//
// It follows the project naming convention used for other strategy handlers.
// The API is intentionally minimal so that tests can exercise the core logic
// without external dependencies.

type T900x364KRAClassicC050 struct {
	window   time.Duration
	lastJump time.Time
	hasJump  bool
}

// NewKRAClassicC050 creates a new detector with the specified window.
func T900x364NewKRAClassicC050(window time.Duration) *T900x364KRAClassicC050 {
	return &T900x364KRAClassicC050{window: window}
}

// Process receives an event timestamp and two booleans indicating whether the
// event is a jump or a reversal. It returns (reversed, seen) where
// reversed is true if a reversal occurred within the window of the last jump, and
// seen is true when a reversal was processed. If no reversal is processed, seen
// is false.
func (d *T900x364KRAClassicC050) Process(t time.Time, isJump, isReversal bool) (reversed, seen bool) {
	if isJump {
		d.lastJump = t
		d.hasJump = true
	}
	if isReversal {
		seen = true
		if d.hasJump && t.Sub(d.lastJump) <= d.window {
			reversed = true
		}
		// clear state after evaluation
		d.hasJump = false
	}
	return
}

// End of file
