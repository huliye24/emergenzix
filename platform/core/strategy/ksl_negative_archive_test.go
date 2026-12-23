package strategy

import "testing"

func TestNegativeArchive_AddAndRetrieve(t *testing.T) {
	archive := NewNegativeArchive()

	rec := &NegativeRecord{ID: "s1", Version: 1, Outcome: OutcomeRejected, Reason: "market closed", Evidence: ""}
	if err := archive.Add(rec); err != nil {
		t.Fatalf("unexpected error adding record: %v", err)
	}

	// adding duplicate should error
	if err := archive.Add(rec); err == nil {
		t.Fatal("expected error on duplicate record, got nil")
	}

	retrieved, ok := archive.Get("s1", 1)
	if !ok {
		t.Fatal("record not found after addition")
	}
	if retrieved.ID != rec.ID || retrieved.Version != rec.Version || retrieved.Outcome != rec.Outcome {
		t.Fatalf("record mismatch: got %+v, expected %+v", retrieved, rec)
	}
}

func TestNegativeArchive_MultipleRecords(t *testing.T) {
	archive := NewNegativeArchive()

	records := []NegativeRecord{{ID: "a", Version: 1, Outcome: OutcomeRejected},
		{ID: "a", Version: 2, Outcome: OutcomeHold},
		{ID: "b", Version: 1, Outcome: OutcomeInvalid}}

	for _, r := range records {
		rec := r // copy
		if err := archive.Add(&rec); err != nil {
			t.Fatalf("failed to add record %v: %v", rec, err)
		}
	}

	// Verify each exists.
	for _, r := range records {
		got, ok := archive.Get(r.ID, r.Version)
		if !ok {
			t.Fatalf("record %v not found", r)
		}
		if got.Outcome != r.Outcome {
			t.Fatalf("outcome mismatch for %v: got %s, want %s", r, got.Outcome, r.Outcome)
		}
	}
}

func TestNegativeArchive_InvalidFields(t *testing.T) {
	archive := NewNegativeArchive()

	// Empty ID
	if err := archive.Add(&NegativeRecord{ID: "", Version: 1, Outcome: OutcomeRejected}); err == nil {
		t.Fatal("expected error for empty ID")
	}

	// Non‑positive version
	if err := archive.Add(&NegativeRecord{ID: "x", Version: 0, Outcome: OutcomeRejected}); err == nil {
		t.Fatal("expected error for non‑positive version")
	}

	// Unsupported outcome
	if err := archive.Add(&NegativeRecord{ID: "x", Version: 1, Outcome: NegativeOutcome("unknown")}); err == nil {
		t.Fatal("expected error for unsupported outcome")
	}
}
