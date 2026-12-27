package strategy

import "testing"

func TestKILCO08KilCO08ComputeScheduleCost(t *testing.T) {
	g := KILCO08Graph{
		"A": {ID: "A", OpCost: 1, MemBytes: 10, Inputs: []string{}},
		"B": {ID: "B", OpCost: 2, MemBytes: 20, Inputs: []string{"A"}},
		"C": {ID: "C", OpCost: 3, MemBytes: 30, Inputs: []string{}},
	}
	order1 := []string{"A", "B", "C"}
	r1, err := kilco08ComputeScheduleCost(order1, g)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r1.OpCount != 6 || r1.PeakBytes != 30 {
		t.Fatalf("unexpected metrics for order1: %+v", r1)
	}
	// order2 independent node C before B
	order2 := []string{"A", "C", "B"}
	r2, err := kilco08ComputeScheduleCost(order2, g)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r2.OpCount != 6 || r2.PeakBytes != 40 {
		t.Fatalf("unexpected metrics for order2: %+v", r2)
	}
}

func TestKILCO08KilCO08InvalidOrder(t *testing.T) {
	g := KILCO08Graph{
		"A": {ID: "A", OpCost: 1, MemBytes: 10, Inputs: []string{}},
		"B": {ID: "B", OpCost: 2, MemBytes: 20, Inputs: []string{"A"}},
	}
	// B before A should error
	order := []string{"B", "A"}
	if _, err := kilco08ComputeScheduleCost(order, g); err == nil {
		t.Fatalf("expected error for invalid order")
	}
}

func TestKILCO08KilCO08MissingNode(t *testing.T) {
	g := KILCO08Graph{"A": {ID: "A", OpCost: 1, MemBytes: 10, Inputs: []string{}}}
	order := []string{"A", "B"}
	if _, err := kilco08ComputeScheduleCost(order, g); err == nil {
		t.Fatalf("expected error for missing node")
	}
}

func TestKILCO08KilCO08Compare(t *testing.T) {
	g := KILCO08Graph{
		"A": {ID: "A", OpCost: 1, MemBytes: 10, Inputs: []string{}},
		"B": {ID: "B", OpCost: 2, MemBytes: 20, Inputs: []string{"A"}},
		"C": {ID: "C", OpCost: 3, MemBytes: 30, Inputs: []string{"A"}},
	}
	order1 := []string{"A", "B", "C"}
	order2 := []string{"A", "C", "B"}
	r1, r2, err := KilCO08CompareSchedules(order1, order2, g)
	if err != nil {
		t.Fatalf("unexpected compare error: %v", err)
	}
	if r1.OpCount != r2.OpCount {
		t.Fatalf("op count mismatch: %v vs %v", r1.OpCount, r2.OpCount)
	}
	if r1.PeakBytes != r2.PeakBytes {
		t.Logf("peak differs as expected: %d vs %d", r1.PeakBytes, r2.PeakBytes)
	}
}
