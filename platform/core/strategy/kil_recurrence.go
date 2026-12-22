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
	// Map: module -> fingerprint -> slice of versions
	modMap := map[string]map[string][]int{}

	for _, r := range records {
		if r.Module == "" || r.Fingerprint == "" || r.Version <= 0 {
			continue
		}
		if _, ok := modMap[r.Module]; !ok {
			modMap[r.Module] = map[string][]int{}
		}
		modMap[r.Module][r.Fingerprint] = append(modMap[r.Module][r.Fingerprint], r.Version)
	}

	results := make(map[string]RecurrenceResult)

	for mod, fpMap := range modMap {
		total := 0
		recurrence := 0
		for _, vers := range fpMap {
			if len(vers) == 0 {
				continue
			}
			baseline := vers[0]
			for _, v := range vers[1:] {
				if v > baseline {
					recurrence++
				}
			}
			total += len(vers)
		}
		rate := 0.0
		if total > 0 {
			rate = float64(recurrence) / float64(total)
		}
		results[mod] = RecurrenceResult{Module: mod, Total: total, RecurrenceCount: recurrence, Rate: rate}
	}

	return results, nil
}
