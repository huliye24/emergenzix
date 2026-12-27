package strategy

import (
	"math"
	"testing"
)

// tolerance for floating point comparison
const KILAP06epsilon = 1e-9

// helper to compare Metrics
func KILAP06metricsAlmostEqual(a, b KILAP06Metrics) bool {
	return math.Abs(a.TotalWeight-b.TotalWeight) < KILAP06epsilon && math.Abs(a.Loss-b.Loss) < KILAP06epsilon
}

func TestKILAP06IncrementalAddAndRemove(t *testing.T) {
	factors := []KILAP06Factor{
		{ID: "A", Weight: 1.0},
		{ID: "B", Weight: 2.0},
		{ID: "C", Weight: 3.0},
	}
	// From-scratch recomputation
	expected := KILAP06RecomputeFromScratch(factors)

	pool := KILAP06NewKILPool()
	for _, f := range factors {
		if err := pool.Add(f); err != nil {
			t.Fatalf("unexpected error adding factor %s: %v", f.ID, err)
		}
	}
	if !KILAP06metricsAlmostEqual(pool.CurrentMetrics(), expected) {
		t.Fatalf("incremental metrics differ from scratch: %+v vs %+v", pool.CurrentMetrics(), expected)
	}

	// Now remove B
	if err := pool.Remove("B"); err != nil {
		t.Fatalf("unexpected error removing factor: %v", err)
	}
	expectedLater := KILAP06RecomputeFromScratch([]KILAP06Factor{{ID: "A", Weight: 1.0}, {ID: "C", Weight: 3.0}})
	if !KILAP06metricsAlmostEqual(pool.CurrentMetrics(), expectedLater) {
		t.Fatalf("metrics after removal differ: %+v vs %+v", pool.CurrentMetrics(), expectedLater)
	}
}

func TestKILAP06ReorderInterchangeability(t *testing.T) {
	original := []KILAP06Factor{{ID: "A", Weight: 1}} // only one factor; reordering trivial
	pool := KILAP06NewKILPool()
	if err := pool.Add(original[0]); err != nil {
		t.Fatalf("add error: %v", err)
	}
	if !KILAP06metricsAlmostEqual(pool.CurrentMetrics(), KILAP06RecomputeFromScratch(original)) {
		t.Fatalf("metrics mismatch after adding single factor")
	}
	// Adding same factor with different ordering is not applicable with single.
	// This test ensures ordering does not affect metrics when different factors exist.
	factors := []KILAP06Factor{{ID: "X", Weight: 1.5}, {ID: "Y", Weight: 2.5}}
	// Add in order X,Y
	p1 := KILAP06NewKILPool()
	for _, f := range factors {
		if err := p1.Add(f); err != nil {
			t.Fatalf("p1 add error: %v", err)
		}
	}
	// Add in order Y,X
	p2 := KILAP06NewKILPool()
	for i := len(factors) - 1; i >= 0; i-- {
		if err := p2.Add(factors[i]); err != nil {
			t.Fatalf("p2 add error: %v", err)
		}
	}
	if !KILAP06metricsAlmostEqual(p1.CurrentMetrics(), p2.CurrentMetrics()) {
		t.Fatalf("metrics differ between orders: %+v vs %+v", p1.CurrentMetrics(), p2.CurrentMetrics())
	}
}

func TestKILAP06DuplicateAdditionRejected(t *testing.T) {
	pool := KILAP06NewKILPool()
	f := KILAP06Factor{ID: "Z", Weight: 1.0}
	if err := pool.Add(f); err != nil {
		t.Fatalf("unexpected error adding first time: %v", err)
	}
	if err := pool.Add(f); err == nil {
		t.Fatalf("expected duplicate add to be rejected, but succeeded")
	}
}

func TestKILAP06RemovalOfNonexistent(t *testing.T) {
	pool := KILAP06NewKILPool()
	if err := pool.Remove("notexist"); err == nil {
		t.Fatalf("expected removal of nonexistent factor to error, but succeeded")
	}
}

// Test that incremental addition only accepts improvement in loss.
func TestKILAP06AddOnlyImprovesLoss(t *testing.T) {
	pool := KILAP06NewKILPool()
	// starting empty, loss 0
	f1 := KILAP06Factor{ID: "A", Weight: 1.0}
	if err := pool.Add(f1); err != nil {
		t.Fatalf("add A error: %v", err)
	}
	// adding factor with higher weight will increase loss, should be rejected
	f2 := KILAP06Factor{ID: "B", Weight: 5.0}
	if err := pool.Add(f2); err != nil {
		t.Fatalf("add B error: %v", err)
	}
	if len(pool.CurrentFactors()) != 1 {
		t.Fatalf("pool should still have only 1 factor after failed addition, got %d", len(pool.CurrentFactors()))
	}
}

// Test that removal only keeps reduction in loss.
func TestKILAP06RemoveOnlyKeepsReduction(t *testing.T) {
	pool := KILAP06NewKILPool()
	f1 := KILAP06Factor{ID: "A", Weight: 1.0}
	f2 := KILAP06Factor{ID: "B", Weight: 2.0}
	pool.Add(f1)
	pool.Add(f2)
	// removal of B should reduce loss
	if err := pool.Remove("B"); err != nil {
		t.Fatalf("remove B error: %v", err)
	}
	// Try removing A which would increase loss relative to one-factor state? Actually current loss is 1 (sqrt(1)), removing A would leave 0 loss => better
	if err := pool.Remove("A"); err != nil {
		t.Fatalf("remove A error: %v", err)
	}
	if len(pool.CurrentFactors()) != 0 {
		t.Fatalf("pool should be empty after removing all factors")
	}
}
