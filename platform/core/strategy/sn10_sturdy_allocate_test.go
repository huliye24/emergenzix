package strategy

import (
	"reflect"
	"testing"
)

// helper to run allocation
func alloc(pools []Pool, total, reserve int) (map[string]int, int, []string, error) {
	return AllocateSturdyBudget(pools, total, reserve)
}

func TestAllocateConservation(t *testing.T) {
	pools := []Pool{
		{ID: "A", MinCapacity: 10, MaxCapacity: 30, Segments: []Segment{{10, 200}, {10, 100}}},
		{ID: "B", MinCapacity: 5, MaxCapacity: 20, Segments: []Segment{{5, 300}, {5, 50}}},
	}
	allocs, cash, _, err := alloc(pools, 70, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	sum := cash
	for _, v := range allocs {
		sum += v
	}
	if sum != 70 {
		t.Fatalf("budget not conserved: %d != 70", sum)
	}
	if allocs["A"] != 20 || allocs["B"] != 10 {
		t.Fatalf("unexpected allocations: %v", allocs)
	}
}

func TestAllocateUpperLimit(t *testing.T) {
	pools := []Pool{
		{ID: "X", MinCapacity: 8, MaxCapacity: 15, Segments: []Segment{{10, 200}}},
	}
	allocs, cash, _, err := alloc(pools, 25, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allocs["X"] != 15 {
		t.Fatalf("expected pool to hit max 15, got %d", allocs["X"])
	}
	// min 8, reserve 2, remaining 15, allocated 7 to reach max, 8 left for cash
	if cash != 10 {
		t.Fatalf("unexpected cash: %d", cash)
	}
}

func TestAllocateInsufficientMin(t *testing.T) {
	pools := []Pool{
		{ID: "Y", MinCapacity: 12, MaxCapacity: 30, Segments: []Segment{{5, 100}}},
	}
	_, _, _, err := alloc(pools, 10, 5)
	if err == nil {
		t.Fatalf("expected error due to insufficient budget, got nil")
	}
}

func TestDuplicatePoolID(t *testing.T) {
	pools := []Pool{
		{ID: "Z", MinCapacity: 5, MaxCapacity: 10, Segments: []Segment{{2, 50}}},
		{ID: "Z", MinCapacity: 3, MaxCapacity: 8, Segments: []Segment{{1, 60}}},
	}
	_, _, _, err := alloc(pools, 30, 2)
	if err == nil {
		t.Fatalf("expected duplicate ID error")
	}
}

func TestAllocateAllNegativeSegments(t *testing.T) {
	pools := []Pool{
		{ID: "N", MinCapacity: 7, MaxCapacity: 20, Segments: []Segment{{5, -10}, {10, -5}}},
	}
	allocs, cash, _, err := alloc(pools, 25, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allocs["N"] != 7 {
		t.Fatalf("only min should be allocated, got %d", allocs["N"])
	}
	// 25 total, min 7, reserve 3 => remaining 15 allocated 0 -> cash 3+15=18
	if cash != 18 {
		t.Fatalf("unexpected cash: %d", cash)
	}
}

func TestAllocationOrderIndependence(t *testing.T) {
	pools1 := []Pool{
		{ID: "P1", MinCapacity: 4, MaxCapacity: 20, Segments: []Segment{{3, 200}, {2, 100}}},
		{ID: "P2", MinCapacity: 4, MaxCapacity: 20, Segments: []Segment{{2, 200}, {3, 100}}},
	}
	pools2 := []Pool{
		{ID: "P2", MinCapacity: 4, MaxCapacity: 20, Segments: []Segment{{2, 200}, {3, 100}}},
		{ID: "P1", MinCapacity: 4, MaxCapacity: 20, Segments: []Segment{{3, 200}, {2, 100}}},
	}
	a1, c1, _, err1 := alloc(pools1, 60, 5)
	a2, c2, _, err2 := alloc(pools2, 60, 5)
	if err1 != nil || err2 != nil {
		t.Fatalf("unexpected errors: %v %v", err1, err2)
	}
	if !reflect.DeepEqual(a1, a2) || c1 != c2 {
		t.Fatalf("allocations differ for order %#v vs %#v, cash %d vs %d", a1, a2, c1, c2)
	}
}
