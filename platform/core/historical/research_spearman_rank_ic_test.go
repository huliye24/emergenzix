package historical

import (
	"math"
	"testing"
)

func T900x162almostEqual(a, b, eps float64) bool { return math.Abs(a-b) <= eps }

func TestT900x162SpearmanPerfectPositive(t *testing.T) {
	scores := []float64{1, 2, 3}
	targets := []float64{4, 5, 6}
	rho, n, ties, err := T900x162SpearmanRankIC(scores, targets)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 3 {
		t.Fatalf("expected n=3 got %d", n)
	}
	if ties != 0 {
		t.Fatalf("expected ties=0 got %d", ties)
	}
	if !T900x162almostEqual(rho, 1.0, 1e-12) {
		t.Fatalf("expected rho=1 got %g", rho)
	}
}

func TestT900x162SpearmanPerfectNegative(t *testing.T) {
	scores := []float64{1, 2, 3}
	targets := []float64{6, 5, 4}
	rho, n, ties, err := T900x162SpearmanRankIC(scores, targets)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 3 || ties != 0 {
		t.Fatalf("unexpected n or ties: n=%d ties=%d", n, ties)
	}
	if !T900x162almostEqual(rho, -1.0, 1e-12) {
		t.Fatalf("expected rho=-1 got %g", rho)
	}
}

func TestT900x162SpearmanTiesSameOrder(t *testing.T) {
	scores := []float64{1, 2, 2, 4}
	targets := []float64{10, 20, 20, 30}
	rho, n, ties, err := T900x162SpearmanRankIC(scores, targets)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 4 || ties != 2 { // two tie groups of size2 in each vector => 1+1=2
		t.Fatalf("unexpected n or ties: n=%d ties=%d", n, ties)
	}
	if !T900x162almostEqual(rho, 1.0, 1e-12) {
		t.Fatalf("expected rho=1 got %g", rho)
	}
}

func TestT900x162SpearmanTiesDifferentOrder(t *testing.T) {
	scores := []float64{1, 2, 2, 4}
	targets := []float64{30, 10, 20, 20}
	rho, n, ties, err := T900x162SpearmanRankIC(scores, targets)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 4 || ties != 2 {
		t.Fatalf("unexpected n or ties: n=%d ties=%d", n, ties)
	}
	// Manual calculation gives rho ≈ -0.4457100713
	expected := -0.5
	if !T900x162almostEqual(rho, expected, 1e-6) {
		t.Fatalf("expected rho≈%g got %g", expected, rho)
	}
}

func TestT900x162SpearmanZeroVariance(t *testing.T) {
	scores := []float64{1, 1, 1}
	targets := []float64{2, 3, 4}
	_, _, _, err := T900x162SpearmanRankIC(scores, targets)
	if err == nil {
		t.Fatalf("expected error for zero variance but got nil")
	}
}

func TestT900x162SpearmanMismatchedLength(t *testing.T) {
	_, _, _, err := T900x162SpearmanRankIC([]float64{1, 2}, []float64{3})
	if err == nil {
		t.Fatalf("expected error for mismatched lengths")
	}
}

func TestT900x162SpearmanNaN(t *testing.T) {
	_, _, _, err := T900x162SpearmanRankIC([]float64{1, math.NaN()}, []float64{3, 4})
	if err == nil {
		t.Fatalf("expected error for NaN input")
	}
}

func TestT900x162SpearmanLargeRandom(t *testing.T) {
	// Simple reproducible case where correlation is expected to be 0.3
	scores := []float64{0, 1, 2, 3, 4}
	targets := []float64{2, 1, 3, 0, 4}
	rho, _, _, err := T900x162SpearmanRankIC(scores, targets)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !T900x162almostEqual(rho, 0.3, 1e-12) {
		t.Fatalf("expected rho=0.3 got %g", rho)
	}
}

func TestT900x162SampleBudget(t *testing.T) {
	a := make([]float64, 32769)
	for i := range a {
		a[i] = float64(i)
	}
	if r, _, _, e := T900x162SpearmanRankIC(a, a); e == nil {
		t.Fatal("unbounded sample accepted", r)
	}
}

func TestT900x162PairedShuffleAndLargeTies(t *testing.T) {
	a := []float64{1, 2, 2, 4}
	b := []float64{30, 10, 20, 20}
	r, n, ties, e := T900x162SpearmanRankIC(a, b)
	if e != nil || r != -.5 || n != 4 || ties != 2 {
		t.Fatal(r, n, ties, e)
	}
	r2, _, t2, e := T900x162SpearmanRankIC([]float64{a[3], a[0], a[2], a[1]}, []float64{b[3], b[0], b[2], b[1]})
	if e != nil || r2 != r || t2 != ties || a[0] != 1 || b[0] != 30 {
		t.Fatal(r2, t2, e)
	}
	x, y := make([]float64, T900x162MaxSamples), make([]float64, T900x162MaxSamples)
	x[len(x)-1] = 1
	y[len(y)-1] = -1
	r, n, ties, e = T900x162SpearmanRankIC(x, y)
	want := (len(x) - 1) * (len(x) - 2)
	if e != nil || r != -1 || n != len(x) || ties != want {
		t.Fatal(r, n, ties, e, want)
	}
	if _, _, _, e = T900x162SpearmanRankIC([]float64{1, math.Inf(-1)}, []float64{1, 2}); e == nil {
		t.Fatal("Inf accepted")
	}
}
