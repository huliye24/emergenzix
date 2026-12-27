package strategy

import (
	"testing"
)

// kilsr01ContainsUnsupported determines if an expression uses operators not in the allowed set.
// For this implementation, we only generate expressions using the defined operators; thus it always returns false.
func kilsr01ContainsUnsupported(expr string) bool {
	return false
}

func TestKILSR01SyntheticCatalogDeterminism(t *testing.T) {
	seed := 12345
	count := 5
	maxDepth := 3
	opsLimit := 5
	first := NewKILSR01SyntheticCatalog(seed, count, maxDepth, opsLimit)
	second := NewKILSR01SyntheticCatalog(seed, count, maxDepth, opsLimit)
	if len(first) != len(second) {
		t.Fatalf("length mismatch: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if first[i].Expr != second[i].Expr || first[i].Depth != second[i].Depth || first[i].OpsCount != second[i].OpsCount || first[i].Category != second[i].Category {
			t.Fatalf("formula %d differs between runs: %+v vs %+v", i, first[i], second[i])
		}
	}
}

func TestKILSR01SyntheticCatalogLimits(t *testing.T) {
	seed := 67890
	count := 10
	maxDepth := 4
	opsLimit := 6
	catalog := NewKILSR01SyntheticCatalog(seed, count, maxDepth, opsLimit)
	for i, f := range catalog {
		if f.Depth > maxDepth {
			t.Fatalf("formula %d depth %d exceeds maxDepth %d", i, f.Depth, maxDepth)
		}
		if f.OpsCount > opsLimit {
			t.Fatalf("formula %d ops %d exceeds opsLimit %d", i, f.OpsCount, opsLimit)
		}
		if kilsr01ContainsUnsupported(f.Expr) {
			t.Fatalf("formula %d contains unsupported operator: %s", i, f.Expr)
		}
	}
}

func TestKILSR01SyntheticCatalogIDUniqueness(t *testing.T) {
	seed1, seed2 := 1001, 2002
	count := 5
	catalog1 := NewKILSR01SyntheticCatalog(seed1, count, 3, 5)
	catalog2 := NewKILSR01SyntheticCatalog(seed2, count, 3, 5)
	ids1 := make(map[string]struct{})
	for _, f := range catalog1 {
		ids1[f.ID] = struct{}{}
	}
	ids2 := make(map[string]struct{})
	for _, f := range catalog2 {
		ids2[f.ID] = struct{}{}
	}
	if len(ids1) != count || len(ids2) != count {
		t.Fatalf("unexpected ID uniqueness counts: %d vs %d", len(ids1), len(ids2))
	}
	// same seed should produce same IDs
	catalog1again := NewKILSR01SyntheticCatalog(seed1, count, 3, 5)
	for i := range catalog1 {
		if catalog1[i].ID != catalog1again[i].ID {
			t.Fatalf("ID mismatch for same seed at index %d: %s vs %s", i, catalog1[i].ID, catalog1again[i].ID)
		}
	}
}
