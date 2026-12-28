package strategy

import (
	"math"
	"testing"
)

func TestT900x351MinVarianceIdentity(t *testing.T) {
	cov := [][]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	w, err := T900x351MinVariance(cov, nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(w) != 3 {
		t.Fatalf("expected 3 weights, got %d", len(w))
	}
	for _, val := range w {
		if math.Abs(val-1.0/3.0) > 1e-9 {
			t.Errorf("weight %v not equal to 1/3", val)
		}
	}
}

func TestT900x351MinVarianceBounded(t *testing.T) {
	cov := [][]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	lower := []float64{0.2, 0.2, 0.2}
	upper := []float64{1, 1, 1}
	w, err := T900x351MinVariance(cov, lower, upper)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(w) != 3 {
		t.Fatalf("expected 3 weights, got %d", len(w))
	}
	for i, val := range w {
		if val < lower[i]-1e-9 || val > upper[i]+1e-9 {
			t.Errorf("weight %d (%f) out of bounds", i, val)
		}
	}
	// sum should be 1
	sum := 0.0
	for _, val := range w {
		sum += val
	}
	if math.Abs(sum-1) > 1e-9 {
		t.Errorf("weights sum to %f, expected 1", sum)
	}
}

func TestT900x351MinVarianceSingular(t *testing.T) {
	cov := [][]float64{{1, 1}, {1, 1}}
	_, err := T900x351MinVariance(cov, nil, nil)
	if err == nil {
		t.Fatalf("expected error for singular matrix, got nil")
	}
}
