package strategy

import (
	"testing"
)

func TestKILNE13AllocateOperatorBudget_ValidCounts(t *testing.T) {
	results := []KILNE13OperatorResult{
		{Kind: "valid"},
		{Kind: "eligible"},
		{Kind: "valid"},
		{Kind: "invalid"},
		{Kind: "improved"},
		{Kind: "invalid"},
	}

	alloc, err := KILNE13AllocateOperatorBudget(results, 1, 10, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Expected counts: valid=2, eligible=1, invalid=2, improved=1
	// With floor=1, cap=10, totalCap=10, allocations should match counts
	if alloc["valid"] != 2 || alloc["eligible"] != 1 || alloc["invalid"] != 2 || alloc["improved"] != 1 {
		t.Fatalf("unexpected allocation: %v", alloc)
	}
}

func TestKILNE13AllocateOperatorBudget_AllFailures(t *testing.T) {
	results := []KILNE13OperatorResult{
		{Kind: "invalid"},
		{Kind: "invalid"},
		{Kind: "invalid"},
	}

	alloc, err := KILNE13AllocateOperatorBudget(results, 1, 10, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(alloc) != 1 || alloc["invalid"] != 3 {
		t.Fatalf("expected allocation for invalid only, got %v", alloc)
	}
}

func TestKILNE13AllocateOperatorBudget_EqualScores(t *testing.T) {
	results := []KILNE13OperatorResult{
		{Kind: "eligible"},
		{Kind: "improved"},
		{Kind: "eligible"},
		{Kind: "improved"},
	}

	alloc, err := KILNE13AllocateOperatorBudget(results, 1, 10, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Each should have 1 floor + 2 counts = 2? but counts equal 2 each
	if alloc["eligible"] != 2 || alloc["improved"] != 2 {
		t.Fatalf("unexpected allocation: %v", alloc)
	}
}

func TestKILNE13AllocateOperatorBudget_CapExact(t *testing.T) {
	results := []KILNE13OperatorResult{
		{Kind: "valid"},
		{Kind: "valid"},
		{Kind: "valid"},
		{Kind: "eligible"},
		{Kind: "eligible"},
	}

	alloc, err := KILNE13AllocateOperatorBudget(results, 1, 2, 6)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Base allocations: valid=3, eligible=2, floor=1 so >=1. capPerKind=2 so valid capped to 2.
	// After cap, total = 2+2=4, which is <= totalCap=6. Allocation should reflect.
	if alloc["valid"] != 2 || alloc["eligible"] != 2 {
		t.Fatalf("unexpected allocation: %v", alloc)
	}
}

func TestKILNE13AllocateOperatorBudget_EmptyInput(t *testing.T) {
	alloc, err := KILNE13AllocateOperatorBudget(nil, 1, 10, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(alloc) != 0 {
		t.Fatalf("expected empty allocation, got %v", alloc)
	}
}

func TestKILNE13AllocateOperatorBudget_InvalidKind(t *testing.T) {
	results := []KILNE13OperatorResult{{Kind: "unknown"}}
	_, err := KILNE13AllocateOperatorBudget(results, 1, 10, 10)
	if err == nil {
		t.Fatalf("expected error for unknown kind")
	}
}

func TestKILNE13AllocateOperatorBudget_Reproducibility(t *testing.T) {
	results := []KILNE13OperatorResult{
		{Kind: "valid"},
		{Kind: "eligible"},
		{Kind: "improved"},
	}

	alloc1, err := KILNE13AllocateOperatorBudget(results, 1, 10, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	alloc2, err := KILNE13AllocateOperatorBudget(results, 1, 10, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for k, v1 := range alloc1 {
		if v2, ok := alloc2[k]; !ok || v1 != v2 {
			t.Fatalf("allocations differ for key %s: %d vs %d", k, v1, v2)
		}
	}
}
