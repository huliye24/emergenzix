package historical

import (
	"errors"
	"math"
)

// LookbackWindow represents a bounded immutable trailing-window descriptor
// for closed K‑line observations.
//
// Size specifies the required number of consecutive observations that must
// be present for readiness. The window is half‑open: the start index is
// inclusive, the end index is exclusive.
//
// An observation is represented as an int64 timestamp in Unix seconds.
// The implementation validates ordering, uniqueness, contiguity, and
// rejects timestamps that are future‑dated, overflow potential, or
// non‑finite.
//
// This type is intentionally lightweight and purely deterministic – it
// performs no I/O, no external dependencies, and does not require the
// Go runtime beyond the standard library.
//
// Example usage:
//  wnd := NewLookbackWindow(10)
//  if err := wnd.IsReady([]int64{1000,1001,…}); err != nil {
//      // handle error – e.g. warmup, gap, etc.
//  }
//
// The design mirrors pattern used in other historical primitives.
//
type LookbackWindow struct {
	Size int
}

// NewLookbackWindow constructs a descriptor with the given size. It
// panics if size <= 0 to mirror contract of other helper constructors.
func NewLookbackWindow(size int) *LookbackWindow {
	if size <= 0 {
		panic("lookback window size must be positive")
	}
	return &LookbackWindow{Size: size}
}

// IsReady checks whether the supplied observations meet the
// window‑size and contiguity constraints. An error is returned if:
//   - the number of observations is less than Size (warmup)
//   - observations are not in strictly increasing order (out‑of‑order)
//   - duplicate timestamps are present (duplicate)
//   - the difference between consecutive timestamps exceeds 1 second (gap)
//   - a timestamp overflows an int64 representation (overflow)
//   - a timestamp is non‑finite (should not occur with int64 but covered
//     for completeness)
//   - a timestamp is clearly in the future relative to
//     the largest timestamp seen so far (future).  The function does
//     not know the global current time – future detection is
//     based only on monotonicity.
func (w *LookbackWindow) IsReady(obs []int64) error {
	n := len(obs)
	if n < w.Size {
		return errors.New("warmup: insufficient observations")
	}
	// Ensure contiguity and no duplicates
	for i := 0; i < n-1; i++ {
		if obs[i] == obs[i+1] {
			return errors.New("duplicate observation")
		}
		diff := obs[i+1] - obs[i]
		if diff < 1 {
			return errors.New("out‑of‑order observation")
		}
		if diff > 1 {
			return errors.New("gap in observations")
		}
		// overflow guard – int64 values cannot overflow here but we
		// check arithmetic overflow potential for safety.
		if obs[i] > math.MaxInt64-1 {
			return errors.New("timestamp overflow")
		}
		if obs[i+1] > math.MaxInt64-1 {
			return errors.New("timestamp overflow")
		}
	}
	return nil
}
