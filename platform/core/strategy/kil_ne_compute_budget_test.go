package strategy

import "testing"

func TestKILNE21KILNEComputeBudgetProposalDuplication(t *testing.T) {
	b := KILNE21NewKILNEComputeBudget("test", 1000, 1000, 1000, 100)
	ce := KILNE21ResourceCost{CPU: 50, GPU: 20, Wall: 30, Trials: 5}
	if err := b.AddProposal(1, "trial1", "hash1", ce); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// duplicate with same uid and payload ok
	if err := b.AddProposal(1, "trial1", "hash1", ce); err != nil {
		t.Fatalf("unexpected error duplicate same: %v", err)
	}
	// duplicate with diff payload error
	if err := b.AddProposal(1, "trial1", "hash2", ce); err == nil {
		t.Fatalf("expected error on different payload")
	}
}

func TestKILNE21KILNEComputeBudgetOverflow(t *testing.T) {
	b := KILNE21NewKILNEComputeBudget("test", 80, 100, 100, 10)
	ce := KILNE21ResourceCost{CPU: 50, GPU: 50, Wall: 50, Trials: 5}
	if err := b.AddProposal(1, "trial1", "hash1", ce); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := b.AddProposal(2, "trial2", "hash2", ce); err == nil {
		t.Fatalf("expected CPU overflow error")
	}
}

func TestKILNE21KILNEComputeBudgetAttemptCap(t *testing.T) {
	b := KILNE21NewKILNEComputeBudget("test", 1000, 1000, 1000, 1)
	ce := KILNE21ResourceCost{CPU: 10, GPU: 10, Wall: 10, Trials: 1}
	if err := b.AddAttempt(1, "trial1", ce); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := b.AddAttempt(2, "trial1", ce); err == nil {
		t.Fatalf("expected cap error")
	}
}

func TestKILNE21KILNEComputeBudgetGap(t *testing.T) {
	b := KILNE21NewKILNEComputeBudget("test", 1000, 1000, 1000, 10)
	ce := KILNE21ResourceCost{CPU: 10, GPU: 10, Wall: 10, Trials: 1}
	if err := b.AddAttempt(1, "trial1", ce); err != nil {
		t.Fatalf("err: %v", err)
	}
	if err := b.AddAttempt(3, "trial1", ce); err == nil {
		t.Fatalf("expected gap error")
	}
}

func TestKILNE21KILNEComputeBudgetTotals(t *testing.T) {
	b := KILNE21NewKILNEComputeBudget("test", 1000, 1000, 1000, 10)
	ce1 := KILNE21ResourceCost{CPU: 100, GPU: 200, Wall: 300, Trials: 4}
	if err := b.AddProposal(1, "trial1", "h1", ce1); err != nil {
		t.Fatalf("err: %v", err)
	}
	ce2 := KILNE21ResourceCost{CPU: 50, GPU: 60, Wall: 70, Trials: 2}
	if err := b.AddAttempt(1, "trial1", ce2); err != nil {
		t.Fatalf("err: %v", err)
	}
	if b.TotalCPU() != 150 || b.TotalGPU() != 260 || b.TotalWall() != 370 || b.TotalTrials() != 6 {
		t.Fatalf("totals wrong: %d %d %d %d", b.TotalCPU(), b.TotalGPU(), b.TotalWall(), b.TotalTrials())
	}
}
