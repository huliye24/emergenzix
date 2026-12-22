package paper

import (
	"testing"
)

func TestDecisionLedger_Idempotency(t *testing.T) {
	ledger := NewDecisionLedger()
	// create a state with non-zero state, mimicking a valid close
	state := CloseState{Last4HCloseMs: 1000, State: 1}
	// record first decision
	d := ProcessClose(state)
	ledger.Append(d)
	// attempt to append same decision again
	ledger.Append(ProcessClose(state))

	entries := ledger.Entries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Type != "DECISION" {
		t.Fatalf("expected DECISION type, got %s", entries[0].Type)
	}
}

func TestDecisionLedger_Failure(t *testing.T) {
	ledger := NewDecisionLedger()
	// create a state with zero State to simulate failure
	state := CloseState{Last4HCloseMs: 2000}
	d := ProcessClose(state)
	ledger.Append(d)
	// second pass same timestamp
	ledger.Append(ProcessClose(state))

	entries := ledger.Entries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Type != "FAILURE" {
		t.Fatalf("expected FAILURE type, got %s", entries[0].Type)
	}
}
