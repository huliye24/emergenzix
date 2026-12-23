package strategy

import "testing"

func TestFunnelCounts(t *testing.T) {
	f := NewFunnel()
	// Problem A
	f.MarkStage("A", FunnelFunnelStageContact, "")
	f.MarkStage("A", FunnelStagePrediction, "pred1")
	f.MarkStage("A", FunnelStageVerification, "")
	f.MarkStage("A", FunnelStagePrototype, "")
	f.MarkStage("A", FunnelStageReproduction, "")

	// Problem B
	f.MarkStage("B", FunnelFunnelStageContact, "")
	f.MarkStage("B", FunnelStagePrediction, "pred2")
	f.MarkStage("B", FunnelStagePrototype, "")
	f.MarkStage("B", FunnelStageReproduction, "")

	// Problem C duplicate attempts
	for i := 0; i < 10; i++ {
		f.MarkStage("C", FunnelFunnelStageContact, "")
	}

	cs := f.Snapshot()

	if cs.SourceProblems != 3 {
		t.Fatalf("expected 3 source problems, got %d", cs.SourceProblems)
	}
	if cs.ContactCount != 3 {
		t.Fatalf("expected 3 contacts, got %d", cs.ContactCount)
	}
	if cs.PredictionUnique != 2 {
		t.Fatalf("expected 2 unique predictions, got %d", cs.PredictionUnique)
	}
	if cs.VerificationCount != 1 {
		t.Fatalf("expected 1 verification, got %d", cs.VerificationCount)
	}
	if cs.PrototypeCount != 2 {
		t.Fatalf("expected 2 prototypes, got %d", cs.PrototypeCount)
	}
	if cs.ReproductionCount != 2 {
		t.Fatalf("expected 2 reproductions, got %d", cs.ReproductionCount)
	}
	if cs.UnresolvedCount != 1 { // problem C not reproduced
		t.Fatalf("expected 1 unresolved, got %d", cs.UnresolvedCount)
	}

	if f.IsFullyResolved() {
		t.Fatalf("expected Not fully resolved yet")
	}

	// Mark reproduction for C
	f.MarkStage("C", FunnelStageReproduction, "")
	if !f.IsFullyResolved() {
		t.Fatalf("expected fully resolved after adding reproduction")
	}
}

func TestDuplicateStages(t *testing.T) {
	f := NewFunnel()
	f.MarkStage("D", FunnelFunnelStageContact, "")
	f.MarkStage("D", FunnelFunnelStageContact, "") // duplicate
	f.MarkStage("D", FunnelStagePrediction, "pred3")
	f.MarkStage("D", FunnelStagePrediction, "pred3") // duplicate

	cs := f.Snapshot()
	if cs.SourceProblems != 1 {
		t.Fatalf("expected 1 source, got %d", cs.SourceProblems)
	}
	if cs.ContactCount != 1 {
		t.Fatalf("expected 1 contact, got %d", cs.ContactCount)
	}
	if cs.PredictionUnique != 1 {
		t.Fatalf("expected 1 unique prediction, got %d", cs.PredictionUnique)
	}
}
