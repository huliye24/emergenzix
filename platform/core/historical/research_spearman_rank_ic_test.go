package historical

import (
	"math"
	"testing"
)

func r162almostEqual(a, b, eps float64) bool { return math.Abs(a-b) <= eps }

func TestSpearmanPerfectPositive(t *testing.T) {
	scores := []float64{1, 2, 3}
	targets := []float64{4, 5, 6}
	rho, n, ties, err := SpearmanRankIC(scores, targets)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 3 {
		t.Fatalf("expected n=3 got %d", n)
	}
	if ties != 0 {
		t.Fatalf("expected ties=0 got %d", ties)
	}
	if !r162almostEqual(rho, 1.0, 1e-12) {
		t.Fatalf("expected rho=1 got %g", rho)
	}
}

func TestSpearmanPerfectNegative(t *testing.T) {
	scores := []float64{1, 2, 3}
	targets := []float64{6, 5, 4}
	rho, n, ties, err := SpearmanRankIC(scores, targets)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 3 || ties != 0 {
		t.Fatalf("unexpected n or ties: n=%d ties=%d", n, ties)
	}
	if !r162almostEqual(rho, -1.0, 1e-12) {
		t.Fatalf("expected rho=-1 got %g", rho)
	}
}

func TestSpearmanTiesSameOrder(t *testing.T) {
	scores := []float64{1, 2, 2, 4}
	targets := []float64{10, 20, 20, 30}
	rho, n, ties, err := SpearmanRankIC(scores, targets)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 4 || ties != 2 { // two tie groups of size2 in each vector => 1+1=2
		t.Fatalf("unexpected n or ties: n=%d ties=%d", n, ties)
	}
	if !r162almostEqual(rho, 1.0, 1e-12) {
		t.Fatalf("expected rho=1 got %g", rho)
	}
}

func TestSpearmanTiesDifferentOrder(t *testing.T) {
	scores := []float64{1, 2, 2, 4}
	targets := []float64{30, 10, 20, 20}
	rho, n, ties, err := SpearmanRankIC(scores, targets)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 4 || ties != 2 {
		t.Fatalf("unexpected n or ties: n=%d ties=%d", n, ties)
	}
	// Manual calculation gives rho ≈ -2.25 / 4.5 // centered midranks: [-1.5,0,0,1.5] and [1.5,-1.5,0,0]
	expected := -2.25 / 4.5 // centered midranks: [-1.5,0,0,1.5] and [1.5,-1.5,0,0]
	if !r162almostEqual(rho, expected, 1e-6) {
		t.Fatalf("expected rho≈%g got %g", expected, rho)
	}
}

func TestSpearmanZeroVariance(t *testing.T) {
	scores := []float64{1, 1, 1}
	targets := []float64{2, 3, 4}
	_, _, _, err := SpearmanRankIC(scores, targets)
	if err == nil {
		t.Fatalf("expected error for zero variance but got nil")
	}
}

func TestSpearmanMismatchedLength(t *testing.T) {
	_, _, _, err := SpearmanRankIC([]float64{1, 2}, []float64{3})
	if err == nil {
		t.Fatalf("expected error for mismatched lengths")
	}
}

func TestSpearmanNaN(t *testing.T) {
	_, _, _, err := SpearmanRankIC([]float64{1, math.NaN()}, []float64{3, 4})
	if err == nil {
		t.Fatalf("expected error for NaN input")
	}
}

func TestSpearmanLargeRandom(t *testing.T) {
	// Simple reproducible case where correlation is expected to be 0.3
	scores := []float64{0, 1, 2, 3, 4}
	targets := []float64{2, 1, 3, 0, 4}
	rho, _, _, err := SpearmanRankIC(scores, targets)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !r162almostEqual(rho, 0.3, 1e-12) {
		t.Fatalf("expected rho=0.3 got %g", rho)
	}
}
