package strategy

import (
	"math"
	"testing"
)

func TestKILNE03KILNEWeightMutationDeterministic(t *testing.T) {
	parent := []float64{0.0, 1.0, 2.0}
	bounds := []KILNE03KILNEWeightBound{{-10, 10}, {-10, 10}, {-10, 10}}
	step := 1.5
	budget := 2
	seed := int64(987654321)

	one, err := KILNE03KILNEWeightMutation(parent, bounds, step, budget, seed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Same seed should produce the same result
	two, err := KILNE03KILNEWeightMutation(parent, bounds, step, budget, seed)
	if err != nil {
		t.Fatalf("unexpected error on second call: %v", err)
	}
	for i, v := range one {
		if v != two[i] {
			t.Fatalf("deterministic test failed: index %d, %v vs %v", i, v, two[i])
		}
	}
}

func TestKILNE03KILNEWeightMutationDifferentSeeds(t *testing.T) {
	parent := []float64{0.0, 1.0, 2.0}
	bounds := []KILNE03KILNEWeightBound{{-10, 10}, {-10, 10}, {-10, 10}}
	step := 1.5
	budget := 2

	one, _ := KILNE03KILNEWeightMutation(parent, bounds, step, budget, 42)
	two, _ := KILNE03KILNEWeightMutation(parent, bounds, step, budget, 43)

	// It is extremely unlikely that two different seeds produce identical mutation.
	// We'll consider the test passed if at least one element differs.
	identical := true
	for i := range one {
		if one[i] != two[i] {
			identical = false
			break
		}
	}
	if identical {
		t.Fatalf("two different seeds produced identical mutations")
	}
}

func TestKILNE03KILNEWeightMutationZeroStep(t *testing.T) {
	parent := []float64{0.0, 1.0}
	bounds := []KILNE03KILNEWeightBound{{-10, 10}, {-10, 10}}
	step := 0.0
	budget := 1
	x, err := KILNE03KILNEWeightMutation(parent, bounds, step, budget, 1)
	if err == nil {
		t.Fatalf("expected error for zero step, got nil and %v", x)
	}
}

func TestKILNE03KILNEWeightMutationOutOfBounds(t *testing.T) {
	parent := []float64{0.0, 1.0}
	// Mismatch length on bounds
	bounds := []KILNE03KILNEWeightBound{{-10, 10}}
	_, err := KILNE03KILNEWeightMutation(parent, bounds, 1.0, 1, 1)
	if err != KILNE03ErrBadLength {
		t.Fatalf("expected ErrBadLength, got %v", err)
	}

	// Min greater than Max
	bounds = []KILNE03KILNEWeightBound{{10, -10}, {-10, 10}}
	_, err = KILNE03KILNEWeightMutation(parent, bounds, 1.0, 1, 1)
	if err != KILNE03ErrBadBounds {
		t.Fatalf("expected ErrBadBounds, got %v", err)
	}
}

func TestKILNE03KILNEWeightMutationNonfiniteParent(t *testing.T) {
	parent := []float64{math.NaN(), 1.0}
	bounds := []KILNE03KILNEWeightBound{{-10, 10}, {-10, 10}}
	_, err := KILNE03KILNEWeightMutation(parent, bounds, 1.0, 1, 1)
	if err != KILNE03ErrNonfiniteParameter {
		t.Fatalf("expected ErrNonfiniteParameter, got %v", err)
	}
}

func TestKILNE03KILNEWeightMutationBudgetExceedsLen(t *testing.T) {
	parent := []float64{0.0, 1.0}
	bounds := []KILNE03KILNEWeightBound{{-10, 10}, {-10, 10}}
	step := 0.5
	budget := 5 // larger than len

	mutated, err := KILNE03KILNEWeightMutation(parent, bounds, step, budget, 7)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(mutated) != len(parent) {
		t.Fatalf("mutated length mismatch: %d vs %d", len(mutated), len(parent))
	}
	// At least one element should differ due to the mutation logic.
	identical := true
	for i := range parent {
		if parent[i] != mutated[i] {
			identical = false
			break
		}
	}
	if identical {
		t.Fatalf("expected at least one mutation, but all values were identical")
	}
}

func TestKILNE03KILNEWeightMutationClipping(t *testing.T) {
	parent := []float64{9.0, -9.0}
	bounds := []KILNE03KILNEWeightBound{{-10, 10}, {-10, 10}}
	step := 5.0
	budget := 2
	mutated, err := KILNE03KILNEWeightMutation(parent, bounds, step, budget, 99)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i, v := range mutated {
		if v < bounds[i].Min || v > bounds[i].Max {
			t.Fatalf("mutated value %f out of bounds [%f,%f]", v, bounds[i].Min, bounds[i].Max)
		}
	}
}
