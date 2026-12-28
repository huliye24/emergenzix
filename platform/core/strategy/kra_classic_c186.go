package strategy

import (
    "github.com/huliye24/emergenzix/platform/core/domain"
)

// LowCycleConfirmation periodically validates that a reference bar (signal)
// is confirmed by the following bar within a predefined maximum interval.
// The default interval is 15 minutes (900000 ms).
// This primitive is intentionally simple and deterministic; tests are
// required to exercise the confirmation logic.

const maxIntervalMilliseconds = 15 * 60 * 1000

// CheckConfirmation returns true if the bar immediately following the
// signal bar occurs within the maximum interval. It ignores the content of
// the bars except for timestamps.
//
// Parameters:
//   - bars: slice of completed market bars ordered by increasing time.
//   - signalIdx: index of the bar that generated the signal.
//
// Conditions for a positive result:
//   1. There is a next bar (len(bars) > signalIdx+1).
//   2. (next.CloseTime - signal.CloseTime) <= maxIntervalMilliseconds.
//
// The function is purely deterministic and has no external side effects.
func CheckConfirmation(bars []domain.Bar, signalIdx int) bool {
    if signalIdx < 0 || signalIdx+1 >= len(bars) {
        return false
    }
    signal := bars[signalIdx]
    next := bars[signalIdx+1]
    diff := next.CloseTime - signal.CloseTime
    return int64(diff) <= maxIntervalMilliseconds
}
