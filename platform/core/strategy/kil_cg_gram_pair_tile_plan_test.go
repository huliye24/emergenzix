package strategy

import (
	"testing"
)

func TestKILCG06PlanAllPairs(t *testing.T) {
	tiles, rem, err := KILCG06PlanPairTiles(3, 2, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rem != 0 {
		t.Fatalf("expected remainder 0, got %d", rem)
	}
	expectedPairs := []KILCG06Pair{{0, 0}, {0, 1}, {0, 2}, {1, 1}, {1, 2}, {2, 2}}
	gotPairs := make([]KILCG06Pair, 0)
	for _, t := range tiles {
		gotPairs = append(gotPairs, t.Pairs...)
	}
	if len(gotPairs) != len(expectedPairs) {
		t.Fatalf("pair count mismatch: got %d, want %d", len(gotPairs), len(expectedPairs))
	}
	for i, p := range gotPairs {
		if p != expectedPairs[i] {
			t.Fatalf("pair %d mismatch: got %v, want %v", i, p, expectedPairs[i])
		}
	}
}

func TestKILCG06TileBlockEdge(t *testing.T) {
	tiles, rem, err := KILCG06PlanPairTiles(3, 5, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rem != 0 {
		t.Fatalf("expected remainder 0, got %d", rem)
	}
	if len(tiles) != 1 {
		t.Fatalf("expected 1 tile, got %d", len(tiles))
	}
}

func TestKILCG06OverBudget(t *testing.T) {
	tiles, rem, err := KILCG06PlanPairTiles(3, 3, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tiles) != 2 {
		t.Fatalf("expected 2 tiles, got %d", len(tiles))
	}
	if rem != 2 {
		t.Fatalf("expected remainder 2, got %d", rem)
	}
	// Ensure scheduled pairs count equals capacity
	count := 0
	for _, t := range tiles {
		count += len(t.Pairs)
	}
	if count != 4 {
		t.Fatalf("expected scheduled 4 pairs, got %d", count)
	}
}

func TestKILCG06InvalidInputs(t *testing.T) {
	if _, _, err := KILCG06PlanPairTiles(0, 1, 0); err == nil {
		t.Fatalf("expected error for zero factorCount")
	}
	if _, _, err := KILCG06PlanPairTiles(1, 0, 0); err == nil {
		t.Fatalf("expected error for zero blockSize")
	}
}

func TestKILCG06DeterministicIDs(t *testing.T) {
	tiles1, _, _ := KILCG06PlanPairTiles(5, 3, 0)
	tiles2, _, _ := KILCG06PlanPairTiles(5, 3, 0)
	if len(tiles1) != len(tiles2) {
		t.Fatalf("tile count mismatch")
	}
	for i := range tiles1 {
		if tiles1[i].ID != tiles2[i].ID {
			t.Fatalf("deterministic ID mismatch at tile %d", i)
		}
	}
}
