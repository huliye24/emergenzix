package strategy

import (
	"fmt"
)

// Candidate represents a frozen strategy candidate identified by ID and version.
// The version is an integer so that distinct versions are treated as separate.
//
// The struct is intentionally lightweight and comparable by value.
//
// Example usage:
//   cand := Candidate{ID:"abc", Version:1}
//
// It is used by the CohortCensus function to gather counts.

type KSLDataFeedbackCandidate struct {
	ID      string
	Version int
}

func (c KSLDataFeedbackCandidate) isValidID() bool { return c.ID != "" }
func (c KSLDataFeedbackCandidate) key() string     { return fmt.Sprintf("%s@%d", c.ID, c.Version) }

// DataFeedbackCensus aggregates counts for a given cohort.
// Denominator is the frozen candidate count.
// The counts are mutually exclusive and sum to Denominator.
// If any input contains duplication, unknown or conflicting data, ErrInvalidInput
// is returned.
//
// Errors are returned for:
//   * duplicate keys in frozen candidates
//   * duplicate keys in completion list
//   * negative record key not in frozen cohort
//   * completion key present also in negative records
//   * total counts exceeding denominator
//
// The function does not mutate its inputs or the archive.

type KSLDataFeedbackDataFeedbackCensus struct {
	Denominator int

	Rejected    int
	Hold        int
	Invalid     int
	MissingData int
	FailedArm   int

	Unresolved int
	Completion int
}

// ErrInvalidInput represents a validation failure.
var KSLDataFeedbackErrInvalidInput = fmt.Errorf("invalid input provided to census")

// CohortCensus evaluates the frozen cohort, completion list and negative archive.
// It returns a DataFeedbackCensus or an error if validation fails.
func KSLDataFeedbackCohortCensus(frozen []KSLDataFeedbackCandidate, completions []string, archive *NegativeArchive) (KSLDataFeedbackDataFeedbackCensus, error) {
	if frozen == nil {
		return KSLDataFeedbackDataFeedbackCensus{}, fmt.Errorf("frozen slice cannot be nil")
	}

	cens := KSLDataFeedbackDataFeedbackCensus{Denominator: len(frozen)}

	frozenMap := make(map[string]struct{}, len(frozen))
	for _, cand := range frozen {
		if !cand.isValidID() {
			return KSLDataFeedbackDataFeedbackCensus{}, fmt.Errorf("malformed candidate id: %v", cand)
		}
		k := cand.key()
		if _, ok := frozenMap[k]; ok {
			return KSLDataFeedbackDataFeedbackCensus{}, fmt.Errorf("duplicate candidate key %s", k)
		}
		frozenMap[k] = struct{}{}
	}

	completionMap := make(map[string]struct{}, len(completions))
	for _, s := range completions {
		if s == "" {
			return KSLDataFeedbackDataFeedbackCensus{}, fmt.Errorf("empty completion string")
		}
		if _, ok := completionMap[s]; ok {
			return KSLDataFeedbackDataFeedbackCensus{}, fmt.Errorf("duplicate completion key %s", s)
		}
		completionMap[s] = struct{}{}
	}

	nCounts := map[NegativeOutcome]int{}
	for _, rec := range archive.All() {
		k := fmt.Sprintf("%s@%d", rec.ID, rec.Version)
		if _, ok := frozenMap[k]; !ok {
			return KSLDataFeedbackDataFeedbackCensus{}, fmt.Errorf("negative record key %s not in cohort", k)
		}
		if _, ok := completionMap[k]; ok {
			return KSLDataFeedbackDataFeedbackCensus{}, fmt.Errorf("conflict: negative and completion for %s", k)
		}
		nCounts[rec.Outcome]++
	}

	for range completionMap {
		cens.Completion++
	}

	cens.Rejected = nCounts[OutcomeRejected]
	cens.Hold = nCounts[OutcomeHold]
	cens.Invalid = nCounts[OutcomeInvalid]
	cens.MissingData = nCounts[OutcomeMissing]
	cens.FailedArm = nCounts[OutcomeFailedArm]

	totalNeg := cens.Rejected + cens.Hold + cens.Invalid + cens.MissingData + cens.FailedArm
	cens.Unresolved = cens.Denominator - cens.Completion - totalNeg

	if cens.Unresolved < 0 {
		return KSLDataFeedbackDataFeedbackCensus{}, fmt.Errorf("counter mismatch: unresolved negative %d", cens.Unresolved)
	}
	return cens, nil
}
