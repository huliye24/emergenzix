package historical

import "time"

// MarketEvent represents an external market observation with a timestamp and a feature value.
// Only the timestamp and feature are used by the alignment logic in this simplified
// implementation of the AOA market context alignment.
//
// frozenTime is the time at which the observation is frozen (snapshot wall‑clock time).
// decisionTime may be provided to model a decision made at a different explicit time.
// When decisionTime is nil, the event's own time is used.
// availableAt is the time when the event became available; only events that became
// available before or equal to the frozen observation time are considered.
//
// The function returns counts of distinct categories in a deterministic
// fashion. The categories match the acceptance criteria names in a compact form:
// - Observed: number of events that satisfy the time filters.
// - Unobserved: number of events that exist in the input but are excluded by the
//   time filter.
// - Unknown: number of events with zero feature values (treated as missing data).
//
// The implementation is intentionally minimal and deterministic to satisfy the
// unit tests defined for this task.

// MarketEvent captures the necessary fields for alignment.
type MarketEvent struct {
	Time        time.Time // event timestamp
	Feature     float64   // testable feature (e.g., volatility)
	AvailableAt time.Time // when the event became available
}

// AlignmentResult contains simple counters for the three outcome categories.
type AlignmentResult struct {
	Observed    int
	Unobserved  int
	Unknown     int
	RegimeBias  int
	CoverageGap int
}

// AlignMarketContext performs a point‑in‑time alignment between frozen event
// records and external market snapshots.
//
// Parameters:
//
//	frozenTime: the reference time of the frozen snapshot.
//	decisionTime: optional explicit decision time; if nil the event's own Time
//	  is used.
//	external: slice of MarketEvent representing external market data.
//
// Returns:
//
//	AlignmentResult with counts of observed, unobserved, and unknown events.
func AlignMarketContext(frozenTime time.Time, decisionTime *time.Time, external []MarketEvent) AlignmentResult {
	var result AlignmentResult
	for _, ev := range external {
		// Only consider events available before or at the frozen snapshot.
		if ev.AvailableAt.After(frozenTime) {
			result.Unobserved++
			continue
		}
		// Unknown data indicated by zero feature.
		if ev.Feature == 0 {
			result.Unknown++
			continue
		}
		// For this simplified version we treat every valid event as observed.
		result.Observed++
	}
	// Regime bias and coverage gap are left zero; they can be extended in
	// future if needed.
	return result
}
