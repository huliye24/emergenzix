package ktb

import "testing"

func TestKILFeedbackLinkBasic(t *testing.T) {
	kl := New()

	rec := HistoryRecord{
		ProblemKey: "Q-001",
		ProposalID: "P-001",
		PublishOp:  "publish",
		FormalID:   "F-001",
		ClaimID:    "C-001",
		Tree:       "T1",
		RunID:      "R-001",
		Outcome:    "accepted",
	}
	if err := kl.Add(rec); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	// Retrieve
	got := kl.Get("Q-001", "P-001")
	if len(got) != 1 {
		t.Fatalf("expected 1 record, got %d", len(got))
	}
	if got[0] != rec {
		t.Fatalf("record mismatch: got %+v", got[0])
	}

	// Outcome filtering
	filtered := HistoryByOutcome(got, "accepted")
	if len(filtered) != 1 {
		t.Fatalf("expected 1 accepted, got %d", len(filtered))
	}
	if !IsAccepted(got) {
		t.Fatalf("IsAccepted returned false for accepted record")
	}
}

func TestDuplicateRunIDSameTree(t *testing.T) {
	kl := New()

	rec1 := HistoryRecord{ProblemKey: "Q-001", ProposalID: "P-001", Tree: "T1", RunID: "R-001", Outcome: "accepted"}
	if err := kl.Add(rec1); err != nil {
		t.Fatalf("Add1 failed: %v", err)
	}
	rec2 := HistoryRecord{ProblemKey: "Q-002", ProposalID: "P-002", Tree: "T1", RunID: "R-001", Outcome: "reject"}
	if err := kl.Add(rec2); err == nil {
		t.Fatalf("expected error on duplicate runway, tree, got nil")
	}
}

func TestDuplicateRunIDDifferentTree(t *testing.T) {
	kl := New()

	rec1 := HistoryRecord{ProblemKey: "Q-001", ProposalID: "P-001", Tree: "T1", RunID: "R-001", Outcome: "accepted"}
	if err := kl.Add(rec1); err != nil {
		t.Fatalf("Add1 failed: %v", err)
	}
	rec2 := HistoryRecord{ProblemKey: "Q-002", ProposalID: "P-002", Tree: "T2", RunID: "R-001", Outcome: "reject"}
	if err := kl.Add(rec2); err != nil {
		t.Fatalf("Add2 failed unexpectedly: %v", err)
	}

	// Both records present
	all := kl.records
	if len(all) != 2 {
		t.Fatalf("expected 2 records, got %d", len(all))
	}
}

func TestUnknownOutcome(t *testing.T) {
	kl := New()
	bad := HistoryRecord{ProblemKey: "Q-001", ProposalID: "P-001", Tree: "T1", RunID: "R-001", Outcome: "unknown"}
	if err := kl.Add(bad); err == nil {
		t.Fatalf("expected error on unknown outcome, got nil")
	}
}
