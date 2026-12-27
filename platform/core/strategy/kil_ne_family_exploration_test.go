package strategy

import "testing"

func TestKILNE23PlanDominantFamily(t *testing.T) {
	famCost := map[string]int{"A": 1, "B": 1}
	evidence := map[string]int{"A": 10, "B": 1}
	alloc, err := KILNE23PlanFamilyExploration(famCost, evidence, 0, 5, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if alloc["A"] != 5 || alloc["B"] != 5 {
		t.Fatalf("expected allocations 5/5 got %+v", alloc)
	}
}

func TestKILNE23PlanNewFamilyPreserved(t *testing.T) {
	famCost := map[string]int{"A": 1, "B": 1, "C": 1}
	evidence := map[string]int{"A": 10, "B": 1}
	alloc, err := KILNE23PlanFamilyExploration(famCost, evidence, 0, 3, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if alloc["A"] != 3 || alloc["B"] != 0 || alloc["C"] != 0 {
		t.Fatalf("expected A=3 others 0 got %+v", alloc)
	}
}

func TestKILNE23ZeroBudget(t *testing.T) {
	famCost := map[string]int{"A": 1}
	evidence := map[string]int{"A": 5}
	alloc, err := KILNE23PlanFamilyExploration(famCost, evidence, 0, 5, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if alloc["A"] != 0 {
		t.Fatalf("expected allocation 0 got %+v", alloc)
	}
}

func TestKILNE23ExactRoundingNoPartial(t *testing.T) {
	famCost := map[string]int{"A": 2, "B": 3}
	evidence := map[string]int{"A": 0, "B": 0}
	alloc, err := KILNE23PlanFamilyExploration(famCost, evidence, 0, 10, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	totalCost := alloc["A"]*famCost["A"] + alloc["B"]*famCost["B"]
	if totalCost != 10 {
		t.Fatalf("expected total cost 10 got %d", totalCost)
	}
	// ensure allocations are integers and not partial
	if alloc["A"] < 0 || alloc["B"] < 0 {
		t.Fatalf("negative allocation found %+v", alloc)
	}
}

func TestKILNE23InvalidParameters(t *testing.T) {
	famCost := map[string]int{"A": 1}
	evidence := map[string]int{"A": 5}
	if _, err := KILNE23PlanFamilyExploration(famCost, evidence, -1, 5, 10); err == nil {
		t.Fatalf("expected error for negative minFloor")
	}
	if _, err := KILNE23PlanFamilyExploration(famCost, evidence, 2, 1, 10); err == nil {
		t.Fatalf("expected error for maxShare<minFloor")
	}
	if _, err := KILNE23PlanFamilyExploration(famCost, evidence, 0, 5, -10); err == nil {
		t.Fatalf("expected error for negative budget")
	}
}
