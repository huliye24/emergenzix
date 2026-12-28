package strategy

import "testing"

func TestKILNE07GenerationCheckpointRegisterAndReceipt(t *testing.T) {
	gc := KILNE07NewGenerationCheckpoint()

	c1 := KILNE07Candidate{ID: "cand1", Seed: 42, Parent: "gen0", Manifest: "hash1", Budget: 100}
	c2 := KILNE07Candidate{ID: "cand2", Seed: 84, Parent: "gen0", Manifest: "hash2", Budget: 200}

	if err := gc.Register(c1); err != nil {
		t.Fatalf("register c1 failed: %v", err)
	}
	if err := gc.Register(c2); err != nil {
		t.Fatalf("register c2 failed: %v", err)
	}
	// duplicate registration should fail
	if err := gc.Register(c1); err == nil {
		t.Fatalf("duplicate registration succeeded")
	}

	// record receipts
	if err := gc.RecordReceipt("cand1", 42, KILNE07StatusAccepted); err != nil {
		t.Fatalf("record receipt c1 failed: %v", err)
	}
	if err := gc.RecordReceipt("cand2", 84, KILNE07StatusTimeout); err != nil {
		t.Fatalf("record receipt c2 failed: %v", err)
	}

	// missing receipt for a candidate that is not registered
	if err := gc.RecordReceipt("cand3", 0, KILNE07StatusInvalid); err == nil {
		t.Fatalf("record receipt for unregistered candidate succeeded")
	}

	// duplicate receipt
	if err := gc.RecordReceipt("cand1", 42, KILNE07StatusInvalid); err == nil {
		t.Fatalf("duplicate receipt succeeded")
	}

	// seed mismatch
	if err := gc.RecordReceipt("cand2", 99, KILNE07StatusAccepted); err == nil {
		t.Fatalf("seed mismatch accepted")
	}

	// isComplete should be true after all receipts recorded
	if !gc.IsComplete() {
		t.Fatalf("checkpoint should be complete after all receipts")
	}

	// summary counts
	summary := gc.Summary()
	if c, ok := summary[KILNE07StatusAccepted]; !ok || c != 1 {
		t.Fatalf("expected 1 accepted, got %d", c)
	}
	if c, ok := summary[KILNE07StatusTimeout]; !ok || c != 1 {
		t.Fatalf("expected 1 timeout, got %d", c)
	}
}

// TestIsComplete should detect missing receipts.
func TestKILNE07IsCompleteMissing(t *testing.T) {
	gc := KILNE07NewGenerationCheckpoint()
	c1 := KILNE07Candidate{ID: "cand1", Seed: 1, Parent: "gen0", Manifest: "h1", Budget: 10}
	gc.Register(c1)
	if gc.IsComplete() {
		t.Fatalf("checkpoint should not be complete without receipt")
	}
}

// TestRecordReceiptUnknownStatus
func TestKILNE07RecordReceiptUnknownStatus(t *testing.T) {
	gc := KILNE07NewGenerationCheckpoint()
	c1 := KILNE07Candidate{ID: "cand1", Seed: 1, Parent: "gen0", Manifest: "h1", Budget: 10}
	gc.Register(c1)
	if err := gc.RecordReceipt("cand1", 1, KILNE07StatusUnknown); err == nil {
		t.Fatalf("unknown status should be rejected")
	}
}
