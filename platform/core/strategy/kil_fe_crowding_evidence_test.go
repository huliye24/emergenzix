package strategy

import (
	"math"
	"testing"
)

func KILFE13approxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestKILFE13KILFENewCrowdingEvidence(t *testing.T) {
	const tol = 1e-9

	t.Run("positive change", func(t *testing.T) {
		ev := KILFE13KILFENewCrowdingEvidence("proxyA", 1.0, []float64{1.1, 1.2, 1.3})
		if ev.Unknown != false {
			t.Fatalf("expected Unknown false, got %v", ev.Unknown)
		}
		if !KILFE13approxEqual(ev.Change, 0.2, tol) {
			t.Fatalf("expected Change 0.2, got %v", ev.Change)
		}
		if ev.Overlap != true {
			t.Fatalf("expected Overlap true, got %v", ev.Overlap)
		}
		if !KILFE13approxEqual(ev.Capacity, 0.2, tol) {
			t.Fatalf("expected Capacity 0.2, got %v", ev.Capacity)
		}
	})

	t.Run("negative change below threshold", func(t *testing.T) {
		ev := KILFE13KILFENewCrowdingEvidence("proxyB", 1.0, []float64{0.97, 0.98, 0.99})
		if ev.Unknown != false {
			t.Fatalf("expected Unknown false, got %v", ev.Unknown)
		}
		if !KILFE13approxEqual(ev.Change, -0.02, tol) {
			t.Fatalf("expected Change -0.02, got %v", ev.Change)
		}
		if ev.Overlap != false {
			t.Fatalf("expected Overlap false, got %v", ev.Overlap)
		}
		if !KILFE13approxEqual(ev.Capacity, 0.02, tol) {
			t.Fatalf("expected Capacity 0.02, got %v", ev.Capacity)
		}
	})

	t.Run("no observations", func(t *testing.T) {
		ev := KILFE13KILFENewCrowdingEvidence("proxyC", 1.0, []float64{})
		if ev.Unknown != true {
			t.Fatalf("expected Unknown true, got %v", ev.Unknown)
		}
	})

	t.Run("threshold boundary positive", func(t *testing.T) {
		ev := KILFE13KILFENewCrowdingEvidence("proxyD", 1.0, []float64{1.05})
		if ev.Overlap != true {
			t.Fatalf("expected Overlap true on boundary, got %v", ev.Overlap)
		}
	})

	t.Run("threshold boundary negative", func(t *testing.T) {
		ev := KILFE13KILFENewCrowdingEvidence("proxyE", 1.0, []float64{0.95})
		if ev.Overlap != true {
			t.Fatalf("expected Overlap true on boundary, got %v", ev.Overlap)
		}
	})
}
