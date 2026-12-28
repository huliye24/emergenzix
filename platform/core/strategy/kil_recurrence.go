package strategy

// ErrorRecord represents a recorded error event for a strategy module.
// Module identifies the logical component; Fingerprint uniquely represents
// the underlying failure instance. Version indicates the progressive
// build or deployment number that produced the record.
// Only positive Version values are meaningful.
//
// The struct is immutable once constructed.
//
// Zero values are considered invalid and will be ignored by recurrence
// calculations.
//
// Exported for testing and future use.
type ErrorRecord struct {
	Module      string
	Fingerprint string
	Version     int
}

// RecurrenceResult holds aggregated recurrence statistics per module.
// Total is the number of recorded error events, RecurrenceCount is the
// number of events that happened after the baseline version for the same
// fingerprint, and Rate is RecurrenceCount/Total (zero if Total is zero).
// The struct is exported for test visibility.
type RecurrenceResult struct {
	Module          string
	Total           int
	RecurrenceCount int
	Rate            float64
}

// ComputeRecurrence aggregates the supplied error records and returns a map
// from module name to its recurrence statistics. Invalid records (empty
// Module or Fingerprint or non‑positive Version) are skipped.
// The function is deterministic and safe for concurrent use.
func ComputeRecurrence(records []ErrorRecord) (map[string]RecurrenceResult, error) {
	// Map: module -> fingerprint -> baseline version
	modBaseline := map[string]map[string]int{}
	// Tracking totals and recurrence per module
	modTotal := map[string]int{}
	modRecurrence := map[string]int{}

	for _, r := range records {
		if r.Module == "" || r.Fingerprint == "" || r.Version <= 0 {
			continue
		}
		if _, ok := modBaseline[r.Module]; !ok {
			modBaseline[r.Module] = map[string]int{}
		}
		// Increment total count for module
		modTotal[r.Module]++
		baseline, exists := modBaseline[r.Module][r.Fingerprint]
		if !exists {
			// First seen record for this fingerprint becomes baseline
			modBaseline[r.Module][r.Fingerprint] = r.Version
			continue
		}
		if r.Version > baseline {
			modRecurrence[r.Module]++
		}
	}

	results := make(map[string]RecurrenceResult)
	for mod, total := range modTotal {
		rec := modRecurrence[mod]
		rate := 0.0
		if total > 0 {
			rate = float64(rec) / float64(total)
		}
		results[mod] = RecurrenceResult{Module: mod, Total: total, RecurrenceCount: rec, Rate: rate}
	}

	return results, nil
}
