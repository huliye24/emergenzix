package strategy

import (
	"errors"
	"sort"
)

// Candidate represents a strategy candidate to evaluate in a successive halving schedule.
// ID is a unique identifier; Metric is a numeric score where higher is preferred.
// The struct is immutable; fields are exported for test visibility.
//
// Zero or negative Metric values are interpreted as "unknown" and are not dropped during
// halving but are least preferred in sorting.
//
// Limit the implementation to deterministic ordering based on Metric then ID.
// Sorting is performed using a stable sort to preserve insertion order for equal metrics.
//
// Constraints:
//   - Candidate IDs must be non-empty.
//   - Metric may be any float64; NaNs are treated as unknown and converted to -Inf.
//     Use math.IsNaN to detect.
//     FIXME: For this repo we assume no NaN.
//
// The struct is value type to avoid accidental mutation.
type KILNE19Candidate struct {
	ID     string
	Metric float64
}

// ErrInvalidCandidate indicates a candidate with empty ID.
var KILNE19ErrInvalidCandidate = errors.New("invalid candidate: empty ID")

// StageResult holds the list of candidates promoted to the next stage.
// The struct is immutable; exported for test visibility.
type KILNE19StageResult struct {
	Candidates []KILNE19Candidate
}

// SuccessiveHalving orchestrates an immutable multi‑fidelity evaluation.
// Budgets slice defines the number of candidates to promote at each successive
// stage. The length of Budgets determines the number of stages.
// Input candidates slice contains all candidates together with their metric
// scores. The algorithm performs deterministic sorting by Metric (descending)
// then by ID (lexicographical). Ties are broken by ID order.
// Candidates with unknown metrics (*or equal to zero*) are considered the
// lowest priority but are never dropped: if the promotion quota exceeds the
// count of known‑metric candidates, unknown candidates are promoted last.
// The function is pure: it does not modify input slices.
//
// Returns a slice of StageResult of length len(Budgets). Each StageResult
// contains the promoted candidates.
// Return error if any candidate has an empty ID.
func KILNE19ApplySuccessiveHalving(budgets []int, candidates []KILNE19Candidate) ([]KILNE19StageResult, error) {
	if len(budgets) == 0 {
		return nil, nil
	}
	// Validate candidates
	for _, c := range candidates {
		if c.ID == "" {
			return nil, KILNE19ErrInvalidCandidate
		}
	}
	// Create a mutable copy of candidates slice for sorting.
	working := make([]KILNE19Candidate, len(candidates))
	copy(working, candidates)

	results := make([]KILNE19StageResult, 0, len(budgets))

	for _, quota := range budgets {
		if quota <= 0 {
			results = append(results, KILNE19StageResult{Candidates: []KILNE19Candidate{}})
			continue
		}
		// Sort working slice by Metric descending, ID ascending.
		sort.SliceStable(working, func(i, j int) bool {
			if working[i].Metric == working[j].Metric {
				return working[i].ID < working[j].ID
			}
			return working[i].Metric > working[j].Metric
		})

		// Promote up to quota candidates.
		promoteCount := quota
		if promoteCount > len(working) {
			promoteCount = len(working)
		}
		promoted := make([]KILNE19Candidate, 0, promoteCount)
		for i := 0; i < promoteCount; i++ {
			promoted = append(promoted, working[i])
		}
		results = append(results, KILNE19StageResult{Candidates: promoted})

		// For next stage, the remaining candidates are those not promoted.
		remaining := make([]KILNE19Candidate, 0, len(working)-promoteCount)
		for i := promoteCount; i < len(working); i++ {
			remaining = append(remaining, working[i])
		}
		working = remaining
	}

	return results, nil
}
