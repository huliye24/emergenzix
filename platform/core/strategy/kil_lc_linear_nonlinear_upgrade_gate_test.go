package strategy

import "testing"

func TestKILLC09EvaluateGate_Accept(t *testing.T) {
	linear := KILLC09NewExampleEvidence("linear", 0.10, 0.08, 0.02, 42, 30, "eff1", 0.1, 1.0)
	nonlinear := KILLC09NewExampleEvidence("nonlinear", 0.15, 0.12, 0.025, 42, 30, "eff1", 0.1, 1.5)

	ok, reason := KILLC09EvaluateGate(linear, nonlinear)
	if !ok {
		t.Fatalf("expected acceptance, got %v: %s", ok, reason)
	}
}

func TestKILLC09EvaluateGate_RejectCost(t *testing.T) {
	linear := KILLC09NewExampleEvidence("linear", 0.10, 0.08, 0.02, 1, 30, "e", 0.1, 1.0)
	nonlinear := KILLC09NewExampleEvidence("nonlinear", 0.12, 0.09, 0.5, 1, 30, "e", 0.1, 1.5)

	ok, _ := KILLC09EvaluateGate(linear, nonlinear)
	if ok {
		t.Fatalf("expected rejection due to cost, got acceptance")
	}
}

func TestKILLC09EvaluateGate_RejectTrain(t *testing.T) {
	linear := KILLC09NewExampleEvidence("linear", 0.12, 0.10, 0.02, 2, 30, "e", 0.1, 1.0)
	nonlinear := KILLC09NewExampleEvidence("nonlinear", 0.10, 0.11, 0.02, 2, 30, "e", 0.1, 1.5)

	ok, _ := KILLC09EvaluateGate(linear, nonlinear)
	if ok {
		t.Fatalf("expected rejection due to train performance")
	}
}

func TestKILLC09EvaluateGate_RejectOOS(t *testing.T) {
	linear := KILLC09NewExampleEvidence("linear", 0.10, 0.12, 0.02, 3, 30, "e", 0.1, 1.0)
	nonlinear := KILLC09NewExampleEvidence("nonlinear", 0.12, 0.10, 0.02, 3, 30, "e", 0.1, 1.5)

	ok, _ := KILLC09EvaluateGate(linear, nonlinear)
	if ok {
		t.Fatalf("expected rejection due to oos performance")
	}
}

func TestKILLC09EvaluateGate_RejectNet(t *testing.T) {
	linear := KILLC09NewExampleEvidence("linear", 0.15, 0.15, 0.02, 4, 30, "e", 0.1, 1.0)
	nonlinear := KILLC09NewExampleEvidence("nonlinear", 0.16, 0.12, 0.050, 4, 30, "e", 0.1, 1.5)
	// linear net: 0.28-0.02=0.26 ; nonlinear net 0.28-0.05=0.23 -> reject
	ok, _ := KILLC09EvaluateGate(linear, nonlinear)
	if ok {
		t.Fatalf("expected rejection due to net benefit")
	}
}
