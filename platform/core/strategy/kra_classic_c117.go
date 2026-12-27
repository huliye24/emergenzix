package strategy

import "time"

// C117Event represents a market event with a timestamp and price.
// The struct is minimal and used exclusively by this strategy for offline diagnostics.
//
// Attributes:
//  - Timestamp: The moment the event occurred.
//  - Price:     The market price observed at that moment.
//
// The Timestamp field is kept even though it is currently unused; this makes
// the type future‑proof for potential time‑based logic without breaking
// existing callers.
//
// Example usage:
//  e := C117Event{Timestamp: time.Now(), Price: 123.45}
//  res := C117DetectBreakout([]C117Event{e}, 100, 90)
//  fmt.Printf("breakout=%v backtrack=%v\n", res.Breakout, res.Backtrack)
//
// Package strategy keeps the implementation simple and deterministic.

// C117Event represents a single market sample.
//
// It lives in the strategy package to avoid import cycles and to keep the
// test harness lightweight.
//
// The type is deliberately unexported beyond its two fields.
//
// Note: The type is exported (capital first letter) so it can be constructed
// in tests.
//
// (The comment above is also used to satisfy linter expectations for
// exported symbols.)
//
//=======================================================================

type KRAC117C117Event struct {
	Timestamp time.Time
	Price     float64
}

// C117Result holds the outcome of a breakup detection run.
//
// Breakout indicates that at least one event exceeded the high threshold.
// Backtrack indicates that following a breakout the price dipped below the
// low threshold, signalling a back‑track.
//
//=======================================================================

type KRAC117C117Result struct {
	Breakout  bool
	Backtrack bool
}

// C117DetectBreakout analyzes a slice of events and returns a C117Result.
// The algorithm is straightforward:
//  1. Detect the first occurrence of Price > highThreshold → breakout.
//  2. After the breakout, find the first event with Price < lowThreshold → backtrack.
//  3. Return the flags.
//
// The function performs no side‑effects and operates in O(n).
func KRAC117C117DetectBreakout(events []KRAC117C117Event, highThreshold, lowThreshold float64) KRAC117C117Result {
	if len(events) == 0 {
		return KRAC117C117Result{}
	}
	breakout := false
	for _, e := range events {
		if e.Price > highThreshold {
			breakout = true
			break
		}
	}
	backtrack := false
	if breakout {
		afterBreakout := false
		for _, e := range events {
			if e.Price > highThreshold {
				afterBreakout = true
			}
			if afterBreakout && e.Price < lowThreshold {
				backtrack = true
				break
			}
		}
	}
	return KRAC117C117Result{Breakout: breakout, Backtrack: backtrack}
}
