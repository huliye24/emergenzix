package historical

import "time"

// KILDNEDN18Example holds a minimal negative correction record.
//
// Each record contains an error, evidence, and the correct action. The
// identifier, category, and verification flag aid in downstream filtering.
// The timestamp is used for ordering or reproducibility.
//
// The struct name and exported variables are prefixed with the task code
// (KILDNEDN18) to guard against accidental collisions. The fields are
// intentionally simple to satisfy the Go 1.22 standard library constraints
// and to keep the compile path deterministic.
//
// Users can add additional records by appending to the KILDNEDN18Examples slice.
// No external data sources are accessed.

type KILDNEDN18Example struct {
	// Identifier for the example. The value is unique across the fixture set.
	ID string
	// Error is the original incorrect decision or code fragment.
	Error string
	// Evidence is a succinct description or fixture that demonstrates the
	// problem.
	Evidence string
	// Correction provides the rectified decision or code.
	Correction string
	// ErrorCategory classifies the nature of the mistake.
	ErrorCategory string
	// Verified indicates that the fixture has passed human review.
	Verified bool
	// Timestamp denotes the creation time in RFC3339 format.
	Timestamp time.Time
}

// KILDNEDN18Examples is the canonical list of negative‑correction
// fixtures that accompany this repository. The slice is intentionally kept
// small for quick unit tests while still exercising the fixture handling
// logic.
//
// The data is confined to literals; no I/O or network calls occur.
var KILDNEDN18Examples = []KILDNEDN18Example{
	{
		ID:            "kildn001",
		Error:         "Miscalculated leverage",
		Evidence:      "Leverage computed as 10x but should be 5x",
		Correction:    "Use correct leverage formula: asset_value / margin_required",
		ErrorCategory: "calculation_error",
		Verified:      true,
		Timestamp:     time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC),
	},
	{
		ID:            "kildn002",
		Error:         "Wrong market data timestamp",
		Evidence:      "Override value was applied to a stale candlestick period",
		Correction:    "Ensure candlesticks are refreshed before calculation",
		ErrorCategory: "data_timestamp_error",
		Verified:      true,
		Timestamp:     time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC),
	},
}
