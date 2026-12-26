package strategy

import (
	"testing"
)

func TestEmptyCohort(t *testing.T) {
	archive := NewNegativeArchive()
	_, err := CohortCensus(nil, nil, archive)
	if err == nil {
		t.Fatalf("expected error for nil frozen slice, got nil")
	}
	// Allow nil? specification may accept empty slice; test both.
	c2, err2 := CohortCensus([]Candidate{}, []string{}, archive)
	if err2 != nil {
		t.Fatalf("unexpected error: %v", err2)
	}
	if c2.Denominator != 0 || c2.Completion != 0 || c2.Unresolved != 0 {
		t.Fatalf("expected all zero counts for empty cohort, got %+v", c2)
	}
}

func TestAllOutcomes(t *testing.T) {
	archive := NewNegativeArchive()

	archive.Add(&NegativeRecord{ID: "a", Version: 1, Outcome: OutcomeRejected})
	archive.Add(&NegativeRecord{ID: "b", Version: 1, Outcome: OutcomeHold})
	archive.Add(&NegativeRecord{ID: "c", Version: 1, Outcome: OutcomeInvalid})
	archive.Add(&NegativeRecord{ID: "d", Version: 1, Outcome: OutcomeMissing})
	archive.Add(&NegativeRecord{ID: "e", Version: 1, Outcome: OutcomeFailedArm})
	// Denominator 5
	c, err := CohortCensus([]Candidate{{ID: "a", Version: 1}, {ID: "b", Version: 1}, {ID: "c", Version: 1}, {ID: "d", Version: 1}, {ID: "e", Version: 1}}, []string{}, archive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Rejected != 1 || c.Hold != 1 || c.Invalid != 1 || c.MissingData != 1 || c.FailedArm != 1 {
		t.Fatalf("counts incorrect: %+v", c)
	}
	if c.Unresolved != 0 || c.Completion != 0 {
		t.Fatalf("unexpected unresolved/completion: %+v", c)
	}
}

func TestDuplicateFrozen(t *testing.T) {
	archive := NewNegativeArchive()
	candidates := []Candidate{{ID: "x", Version: 1}, {ID: "x", Version: 1}}
	_, err := CohortCensus(candidates, []string{}, archive)
	if err == nil {
		t.Fatal("expected error for duplicate frozen keys")
	}
}

func TestDuplicateCompletion(t *testing.T) {
	archive := NewNegativeArchive()
	candidates := []Candidate{{ID: "x", Version: 1}}
	completion := []string{"x@1", "x@1"}
	_, err := CohortCensus(candidates, completion, archive)
	if err == nil {
		t.Fatal("expected error for duplicate completions")
	}
}

func TestNegativeNotInCohort(t *testing.T) {
	archive := NewNegativeArchive()
	archive.Add(&NegativeRecord{ID: "y", Version: 1, Outcome: OutcomeRejected})
	candidates := []Candidate{{ID: "x", Version: 1}}
	_, err := CohortCensus(candidates, []string{}, archive)
	if err == nil {
		t.Fatal("expected error for negative not in cohort")
	}
}

func TestConflictCompletionAndNegative(t *testing.T) {
	archive := NewNegativeArchive()
	archive.Add(&NegativeRecord{ID: "x", Version: 1, Outcome: OutcomeHold})
	candidates := []Candidate{{ID: "x", Version: 1}}
	completion := []string{"x@1"}
	_, err := CohortCensus(candidates, completion, archive)
	if err == nil {
		t.Fatal("expected error for conflict completion and negative")
	}
}

func TestCounterMismatch(t *testing.T) {
	archive := NewNegativeArchive()
	archive.Add(&NegativeRecord{ID: "a", Version: 1, Outcome: OutcomeRejected})
	candidates := []Candidate{{ID: "a", Version: 1}, {ID: "b", Version: 1}}
	completion := []string{"a@1", "b@1"}
	// This should produce 2 completions but 1 negative, denominator 2 -> unresolved -1
	_, err := CohortCensus(candidates, completion, archive)
	if err == nil {
		t.Fatal("expected error for counter mismatch")
	}
}

func TestDistinctVersions(t *testing.T) {
	archive := NewNegativeArchive()
	archive.Add(&NegativeRecord{ID: "x", Version: 1, Outcome: OutcomeRejected})
	archive.Add(&NegativeRecord{ID: "x", Version: 2, Outcome: OutcomeHold})
	candidates := []Candidate{{ID: "x", Version: 1}, {ID: "x", Version: 2}}
	c, err := CohortCensus(candidates, []string{}, archive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Rejected != 1 || c.Hold != 1 {
		t.Fatalf("expected 1 of each: %+v", c)
	}
}

func TestMixed(t *testing.T) {
	archive := NewNegativeArchive()
	archive.Add(&NegativeRecord{ID: "x", Version: 1, Outcome: OutcomeRejected})
	archive.Add(&NegativeRecord{ID: "y", Version: 1, Outcome: OutcomeHold})
	candidates := []Candidate{{ID: "x", Version: 1}, {ID: "y", Version: 1}, {ID: "z", Version: 1}}
	completion := []string{"z@1"}
	c, err := CohortCensus(candidates, completion, archive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Completion != 1 || c.Rejected != 1 || c.Hold != 1 || c.Unresolved != 0 {
		t.Fatalf("counts mismatch: %+v", c)
	}
}
