package strategy

import "time"

// Callback represents an individual trade callback record containing a timestamp and success flag.
// The Timestamp field is included for completeness but is not used in the basic quality
// scoring logic that only cares about the Success value. It enables future extensions
// that might weight callbacks differently based on recency.
//
// The struct is exported to allow external test code to construct test data.
// It should not be regarded as a public API for production usage without
// proper validation.
//
// Note: no time zone conversion is performed; tests use zero value or
// time.Now() without zone considerations.
//
//

type Callback struct {
	Timestamp time.Time
	Success   bool
}

// KRAClassicC280 implements a deterministic callback quality scoring mechanism.
// The current approach simply returns the fraction of successful callbacks
// over the total number of callbacks. A zero result is returned when the slice
// is empty to avoid a division‑by‑zero panic.
//
// The struct exists primarily to match the naming convention used by
// other KRA implementations in the repo. It currently has no internal state.
//
// Example:
//   var kra KRAClassicC280
//   score := kra.Score([]Callback{{Success:true},{Success:false}})
//   // score == 0.5
//
//
// The method accepts a slice of Callback objects and returns a score
// in the inclusive range [0,1]. It is intentionally pure and contains no I/O
// or external dependencies.
//
//
// The implementation is straightforward: count successes, divide by length.
// If len(callbacks)==0 return 0.
//
//

// KRAClassicC280 is a marker type used to group related scoring logic.
// It follows the convention used across the strategy package.
//
//

type KRAClassicC280 struct{}

// Score calculates the fraction of successful callbacks.
//
// Parameters
//   callbacks: slice of Callback instances.
//
// Returns
//   a float64 in [0,1] representing the success ratio. If no callbacks
//   are provided the return value is 0.
//
func (k KRAClassicC280) Score(callbacks []Callback) float64 {
	if len(callbacks) == 0 {
		return 0
	}
	var successCount int
	for _, cb := range callbacks {
		if cb.Success {
			successCount++
		}
	}
	return float64(successCount) / float64(len(callbacks))
}
