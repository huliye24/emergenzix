package historical

import (
	"math"
	"sort"
)

// Sample contains metadata for a single observation.
// Availability: feature availability timestamp (ms since epoch)
// Decision: decision timestamp (ms since epoch)
// Label: label completion timestamp (ms since epoch)
// ID: unique sample identifier
// All timestamps are expected to be non-negative.
// The audit enforces several safety contracts ensuring proper
// rolling‑origin splits.
//
// The function returns a slice of violations.  If the slice is
// empty, the supplied data satisfies all preconditions.
//
// The ordering of returned violations is deterministic: sorted by
// Code then ID.
//
// The allowed inputs are the sample slice and the split parameters:
//   fitCutoff: timestamp of the cutoff used for train fitting
//   testStart, testEnd: inclusive start, exclusive end window for
//        test decisions
//   embargo: duration in ms that must elapse between fitCutoff and
//        the first test decision
//   trainIDs, testIDs: sets of sample IDs belonging to train and
//        test partitions.  These sets are expected to be disjoint
//        and non‑empty.
//
// Any violation results in an entry in the slice with a specific
// code and the offending sample ID (or the special key when the
// violation is not per‑sample).
//
// The function is deliberately minimal and performs no I/O or
// external calls.
// --------------------------------------------------------------------
// Violation codes:
//   1 – Missing or unknown metadata (sample ID not in train or test)
//   2 – Time ordering violation (availability > decision or decision > label)
//   3 – Duplicate sample ID
//   4 – ID disjointness violation (train and test ID sets intersect)
//   5 – Embargo violation (fitCutoff + embargo >= first test decision)
//   6 – Integer overflow when adding embargo
//   7 – Test time window violation (decision not in start..end)
//   8 – Training label after cutoff
// --------------------------------------------------------------------

type Violation struct {
	Code int
	ID   string
}

type Sample struct {
	ID           string
	Availability int64
	Decision     int64
	Label        int64
}

// Audit verifies that samples adhere to a constrained rolling‑origin
// specification.  It performs the following checks:
//   - Every sample ID must belong to one of the provided train or
//     test ID sets.
//   - Sample IDs must be unique.
//   - Training samples must have feature and label timestamps <=
//     fitCutoff.
//   - Test samples must satisfy Availability <= Decision and
//     Decision within [testStart, testEnd).
//   - No overlapping IDs between train and test sets.
//   - Embargo window: fitCutoff + embargo < first test decision.
//   - Arithmetic overflow when adding embargo must be detected.
//
// The function never modifies the input slice.
func Audit(samples []Sample, fitCutoff int64, testStart int64, testEnd int64, embargo int64, trainIDs map[string]struct{}, testIDs map[string]struct{}) []Violation {
	var violations []Violation
	// Detect duplicate IDs
	seen := make(map[string]struct{})
	for _, s := range samples {
		if _, ok := seen[s.ID]; ok {
			violations = append(violations, Violation{Code: 3, ID: s.ID})
		}
		seen[s.ID] = struct{}{}
	}

	// Check disjointness of train and test sets
	for id := range trainIDs {
		if _, ok := testIDs[id]; ok {
			violations = append(violations, Violation{Code: 4, ID: id})
		}
	}

	if len(trainIDs) == 0 || len(testIDs) == 0 {
		// not a violation per sample; can return generic code if needed
	}

	// Track first test decision
	var firstTestDecision int64 = math.MaxInt64
	for _, s := range samples {
		// Unknown ID
		if _, ok := trainIDs[s.ID]; !ok {
			if _, ok2 := testIDs[s.ID]; !ok2 {
				violations = append(violations, Violation{Code: 1, ID: s.ID})
				continue
			}
		}

		// Time ordering
		if s.Availability > s.Decision {
			violations = append(violations, Violation{Code: 2, ID: s.ID})
		}
		if _, train := trainIDs[s.ID]; (train || s.Label != 0) && s.Decision > s.Label {
			violations = append(violations, Violation{Code: 2, ID: s.ID})
		}

		// Train tests
		if _, ok := trainIDs[s.ID]; ok {
			if s.Availability > fitCutoff || s.Label > fitCutoff {
				violations = append(violations, Violation{Code: 8, ID: s.ID})
			}
		}

		// Test tests
		if _, ok := testIDs[s.ID]; ok {
			if s.Decision < testStart || s.Decision >= testEnd {
				violations = append(violations, Violation{Code: 7, ID: s.ID})
			}
			if s.Availability > s.Decision {
				violations = append(violations, Violation{Code: 2, ID: s.ID})
			}
			if s.Decision < firstTestDecision {
				firstTestDecision = s.Decision
			}
		}
	}

	// Embargo check (only if we found at least one test decision)
	if firstTestDecision != math.MaxInt64 {
		// detect overflow
		if embargo < 0 || fitCutoff > math.MaxInt64-embargo {
			violations = append(violations, Violation{Code: 6, ID: ""})
		} else if fitCutoff+embargo >= firstTestDecision {
			violations = append(violations, Violation{Code: 5, ID: ""})
		}
	}

	// Sort deterministically
	sort.Slice(violations, func(i, j int) bool {
		if violations[i].Code == violations[j].Code {
			return violations[i].ID < violations[j].ID
		}
		return violations[i].Code < violations[j].Code
	})
	return violations
}
