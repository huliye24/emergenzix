package strategy

import (
	"testing"
)

func TestTrialLedgerBasic(t *testing.T) {
	// Setup ledger
	ledger := NewTrialLedger("test", 1000, 5, 10)

	// Add proposal
	if err := ledger.AddProposal(1, "trial1", "hashA", 100); err != nil {
		t.Fatalf("AddProposal failed: %v", err)
	}

	// Duplicate idempotent
	if err := ledger.AddProposal(1, "trial1", "hashA", 100); err != nil {
		t.Fatalf("Idempotent proposal failed: %v", err)
	}

	// Different payload should reject
	if err := ledger.AddProposal(2, "trial1", "hashB", 100); err == nil {
		t.Fatalf("Expected error on duplicate different payload")
	}

	// Add attempt
	if err := ledger.AddAttempt(1, "trial1", 200); err != nil {
		t.Fatalf("AddAttempt failed: %v", err)
	}

	// Idempotent attempt
	if err := ledger.AddAttempt(1, "trial1", 200); err != nil {
		t.Fatalf("Idempotent attempt failed: %v", err)
	}

	// Gap detection
	if err := ledger.AddAttempt(3, "trial1", 200); err == nil {
		t.Fatalf("Expected gap error for attempt 3 after 1")
	}

	// Fill the remaining budget: 100 + 200 + 700 = 1000.
	if err := ledger.AddProposal(3, "trial2", "hashC", 700); err != nil {
		t.Fatalf("AddProposal failed: %v", err)
	}
	// Should exceed cap 1000
	if err := ledger.AddProposal(4, "trial3", "hashD", 1); err == nil {
		t.Fatalf("Expected error on budget exhaustion")
	}
	// Replaying the exact full-cost proposal remains idempotent at cap.
	if err := ledger.AddProposal(3, "trial2", "hashC", 700); err != nil {
		t.Fatalf("Idempotent proposal at cap failed: %v", err)
	}
}

func TestReplayAndRestart(t *testing.T) {
	events := []Event{
		{UID: 1, Trial: "t1", Kind: proposalKind, Hash: "h1", Cost: 50},
		{UID: 1, Trial: "t1", Kind: attemptKind, Cost: 10},
		{UID: 2, Trial: "t1", Kind: attemptKind, Cost: 20},
		{UID: 1, Trial: "t2", Kind: proposalKind, Hash: "h2", Cost: 30},
		{UID: 1, Trial: "t2", Kind: attemptKind, Cost: 5},
	}

	ledger1, err := Replay("replay", 200, 10, 10, events)
	if err != nil {
		t.Fatalf("Replay failed: %v", err)
	}

	// Restart: new ledger, same events
	ledger2, err := Replay("replay", 200, 10, 10, events)
	if err != nil {
		t.Fatalf("Replay after restart failed: %v", err)
	}

	if ledger1.TotalProposals() != ledger2.TotalProposals() || ledger1.TotalAttempts() != ledger2.TotalAttempts() || ledger1.TotalCost() != ledger2.TotalCost() {
		t.Fatalf("State mismatch after replay: got %v vs %v", ledger1, ledger2)
	}
}
