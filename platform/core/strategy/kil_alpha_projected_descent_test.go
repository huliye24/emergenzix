package strategy

import (
	"math"
	"testing"
)

func TestProjectedGradientUnconstrained(t *testing.T) {
	gram := [][]float64{{1, 0}, {0, 1}}
	target := []float64{2, 3}
	lower := []float64{0, 0}
	upper := []float64{math.Inf(1), math.Inf(1)}
	lambda := 0.0
	maxIter := 100
	tol := 1e-10
	w, trace, status := ProjectedGradientOptimize(gram, target, lower, upper, lambda, maxIter, tol)
	if status != "converged" {
		t.Fatalf("expected converged, got %s", status)
	}
	if math.Abs(w[0]-2) > 1e-9 || math.Abs(w[1]-3) > 1e-9 {
		t.Fatalf("unexpected weights %v", w)
	}
	if len(trace) < 1 {
		t.Fatalf("trace must not be empty")
	}
}

func TestProjectedGradientMildBound(t *testing.T) {
	gram := [][]float64{{1, 0}, {0, 1}}
	target := []float64{5, 5}
	lower := []float64{0, 0}
	upper := []float64{1, 1}
	lambda := 0.0
	w, _, status := ProjectedGradientOptimize(gram, target, lower, upper, lambda, 100, 1e-10)
	if status != "converged" && status != "iterations_exceeded" {
		t.Fatalf("unexpected status %s", status)
	}
	if math.Abs(w[0]-1) > 1e-9 || math.Abs(w[1]-1) > 1e-9 {
		t.Fatalf("unexpected weights %v", w)
	}
}

func TestProjectedGradientRidgeSingular(t *testing.T) {
	gram := [][]float64{{1, 0}, {0, 0}}
	target := []float64{1, 0}
	lower := []float64{0, 0}
	upper := []float64{math.Inf(1), math.Inf(1)}
	lambda := 1.0
	w, _, status := ProjectedGradientOptimize(gram, target, lower, upper, lambda, 100, 1e-10)
	if status != "converged" && status != "iterations_exceeded" {
		t.Fatalf("unexpected status %s", status)
	}
	// solution should satisfy (1+lambda)*w0 = 1 => w0 = 0.5
	if math.Abs(w[0]-0.5) > 1e-9 {
		t.Fatalf("unexpected weight %v", w)
	}
}

func TestProjectedGradientInitialOutOfBounds(t *testing.T) {
	gram := [][]float64{{1, 0}, {0, 1}}
	target := []float64{10, 10}
	lower := []float64{0, 0}
	upper := []float64{5, 5}
	lambda := 0.0
	w, _, _ := ProjectedGradientOptimize(gram, target, lower, upper, lambda, 0, 1e-10)
	if math.Abs(w[0]-5) > 1e-9 || math.Abs(w[1]-5) > 1e-9 {
		t.Fatalf("weights should be clipped to bounds %v", w)
	}
}

func TestProjectedGradientZeroSteps(t *testing.T) {
	gram := [][]float64{{1, 0}, {0, 1}}
	target := []float64{1, 2}
	lower := []float64{0, 0}
	upper := []float64{math.Inf(1), math.Inf(1)}
	lambda := 0.0
	_, _, status := ProjectedGradientOptimize(gram, target, lower, upper, lambda, 0, 1e-10)
	if status != "iterations_exceeded" && status != "converged" {
		t.Fatalf("unexpected status %s", status)
	}
}

func TestProjectedGradientOverflow(t *testing.T) {
	gram := [][]float64{{1e308, 0}, {0, 1e308}}
	target := []float64{1e308, 1e308}
	lower := []float64{0, 0}
	upper := []float64{math.Inf(1), math.Inf(1)}
	lambda := 1e308
	_, _, status := ProjectedGradientOptimize(gram, target, lower, upper, lambda, 10, 1e-10)
	if status == "converged" {
		t.Fatalf("expected invalid due to overflow")
	}
}

func TestProjectedGradientDeterministic(t *testing.T) {
	gram := [][]float64{{1, 0}, {0, 1}}
	target := []float64{3, -1}
	lower := []float64{-10, -10}
	upper := []float64{10, 10}
	lambda := 0.5
	w1, trace1, _ := ProjectedGradientOptimize(gram, target, lower, upper, lambda, 100, 1e-10)
	w2, trace2, _ := ProjectedGradientOptimize(gram, target, lower, upper, lambda, 100, 1e-10)
	if len(trace1) != len(trace2) {
		t.Fatalf("traces length differ")
	}
	for i := range w1 {
		if math.Abs(w1[i]-w2[i]) > 1e-12 {
			t.Fatalf("weights differ %v vs %v", w1, w2)
		}
	}
	if len(trace1) > 1 {
		for i := 1; i < len(trace1); i++ {
			if trace1[i] < trace1[i-1]-1e-12 {
				t.Fatalf("objective did not monotonically increase, traces %v", trace1)
			}
		}
	}
}
