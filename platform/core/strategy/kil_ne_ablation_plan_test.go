package strategy

import (
	"fmt"
	"testing"
)

func TestKILNE09NewKILNEAblationPlanRemoveMultiple(t *testing.T) {
	base := "genome1"
	factors := []string{"F1", "F2", "F3"}
	ablate := []string{"F1", "F3"}
	plan, err := KILNE09NewKILNEAblationPlan(base, factors, ablate, 42, 1, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plan.Ablations) != 2 || plan.Ablations[0] != "F1" || plan.Ablations[1] != "F3" {
		t.Errorf("unexpected ablations: %v", plan.Ablations)
	}
}

func TestKILNE09NewKILNEAblationPlanRequiredFeature(t *testing.T) {
	base := "genome1"
	factors := []string{"F1", "F2"}
	ablate := []string{"F3"}
	plan, err := KILNE09NewKILNEAblationPlan(base, factors, ablate, 1, 1, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plan.Unsupported) != 1 || plan.Unsupported[0] != "F3" {
		t.Errorf("unexpected unsupported list: %v", plan.Unsupported)
	}
}

func TestKILNE09NewKILNEAblationPlanDuplicateIDs(t *testing.T) {
	base := "g"
	factors := []string{"A", "B"}
	ablate := []string{"A", "A", "B"}
	plan, err := KILNE09NewKILNEAblationPlan(base, factors, ablate, 0, 0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plan.Ablations) != 2 || plan.Ablations[0] != "A" || plan.Ablations[1] != "B" {
		t.Errorf("duplicate removal failed: %v", plan.Ablations)
	}
}

func TestKILNE09NewKILNEAblationPlanCardinality(t *testing.T) {
	base := "b"
	factors := make([]string, 0, 200)
	for i := 0; i < 200; i++ {
		factors = append(factors, fmt.Sprintf("F%d", i))
	}
	ablate := factors[:101]
	_, err := KILNE09NewKILNEAblationPlan(base, factors, ablate, 0, 0, 0)
	if err == nil {
		t.Fatalf("expected error for over max size, got none")
	}
}

func TestKILNE09NewKILNEAblationPlanDeterministicReplay(t *testing.T) {
	base := "b"
	factors := []string{"X", "Y"}
	ablate := []string{"X"}
	p1, _ := KILNE09NewKILNEAblationPlan(base, factors, ablate, 99, 2, 3)
	p2, _ := KILNE09NewKILNEAblationPlan(base, factors, ablate, 99, 2, 3)
	if len(p1.TrialKeys) != len(p2.TrialKeys) {
		t.Errorf("trial key lengths differ")
	}
	for i := range p1.TrialKeys {
		if p1.TrialKeys[i] != p2.TrialKeys[i] {
			t.Errorf("deterministic replay failed at index %d: %s vs %s", i, p1.TrialKeys[i], p2.TrialKeys[i])
		}
	}
}
