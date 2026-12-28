package strategy

import "testing"

func TestKILNE11KILNEPathExplanationLinear(t *testing.T) {
	act := map[string]float64{"A": 1, "B": 2, "C": 6}
	e := []KILNE11Edge{{From: "A", To: "B", Weight: 2}, {From: "B", To: "C", Weight: 3}}
	exp, err := KILNE11NewKILNEPathExplanation(act, e)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if v, ok := exp.EdgeContributions["A->B"]; !ok || v != 2 {
		t.Errorf("expected A->B contribution 2, got %v", v)
	}
	if v, ok := exp.EdgeContributions["B->C"]; !ok || v != 6 {
		t.Errorf("expected B->C contribution 6, got %v", v)
	}

	for _, n := range []string{"A", "B", "C"} {
		if r := exp.NodeResiduals[n]; r != 0 {
			t.Errorf("expected residual 0 for %s, got %v", n, r)
		}
	}
}

func TestKILNE11KILNEPathExplanationResidual(t *testing.T) {
	act := map[string]float64{"A": 1, "B": 2, "C": 7}
	e := []KILNE11Edge{{From: "A", To: "B", Weight: 2}, {From: "B", To: "C", Weight: 3}}
	exp, err := KILNE11NewKILNEPathExplanation(act, e)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if r, ok := exp.NodeResiduals["C"]; !ok || r != 1 {
		t.Errorf("expected residual 1 for C, got %v", r)
	}
}

func TestKILNE11KILNEPathExplanationMissingNode(t *testing.T) {
	act := map[string]float64{"A": 1, "B": 2}
	e := []KILNE11Edge{{From: "A", To: "B", Weight: 2}, {From: "B", To: "C", Weight: 3}}
	if _, err := KILNE11NewKILNEPathExplanation(act, e); err == nil {
		t.Fatalf("expected error for missing node C, got nil")
	}
}

func TestKILNE11KILNEPathExplanationCycle(t *testing.T) {
	act := map[string]float64{"A": 1, "B": 2}
	e := []KILNE11Edge{{From: "A", To: "B", Weight: 2}, {From: "B", To: "A", Weight: 3}}
	if _, err := KILNE11NewKILNEPathExplanation(act, e); err == nil {
		t.Fatalf("expected error for cycle, got nil")
	}
}
