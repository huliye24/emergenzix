package historical

import (
	"sort"
	"time"
)

// KILRDAPRD02Record represents a caller‑supplied research knowledge record.
// It contains sufficient metadata for eligibility and deterministic ranking.
// All fields are exported for testability but treated as read‑only.
// The prefix KILRDAPRD02 aligns with the task requirement.
//
// Note: Only the fields used in the query logic are defined; additional
// fields can be added without impacting current functionality.
type KILRDAPRD02Record struct {
	ID              string    // unique identifier
	DecisionTime    time.Time // when the knowledge became accepted
	Instrument      string
	Regime          string
	Mechanism       string
	EvidenceSource  string
	EvidenceGrade   string
	Scope           string
	Version         string
	Rights          string
	EvidenceBacking string
	MetadataScore   float64 // preregistered score for ranking
}

// KILRDAPRD02AsOfQuery filters the supplied records by a decision cutoff time
// and an optional minimum metadata score. It returns a deterministic ranking
// of eligible records in descending order of MetadataScore. Ties retain the
// original order of the input slice. If maxResults is non‑positive the
// function returns all eligible records.
func KILRDAPRD02AsOfQuery(records []KILRDAPRD02Record, cutoff time.Time, maxResults int, minScore float64) ([]KILRDAPRD02Record, error) {
	// pre‑filter eligible records
	eligible := make([]KILRDAPRD02Record, 0, len(records))
	for _, r := range records {
		if r.DecisionTime.After(cutoff) {
			// record is in the future; skip
			continue
		}
		if r.MetadataScore < minScore {
			// score too low; skip
			continue
		}
		eligible = append(eligible, r)
	}

	// deterministic ranking: sort by score descending, preserving input order
	sort.SliceStable(eligible, func(i, j int) bool {
		return eligible[i].MetadataScore > eligible[j].MetadataScore
	})

	// apply maxResults constraint
	if maxResults > 0 && len(eligible) > maxResults {
		eligible = eligible[:maxResults]
	}

	return eligible, nil
}
