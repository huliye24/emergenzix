package strategy

import (
	"math"
	"testing"
)

func TestT900x332RiskParityWeights_Diagonal(t *testing.T) {
	cov := [][]float64{{2, 0}, {0, 8}}
	weights, err := T900x332RiskParityWeights(cov)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(weights) != 2 {
		t.Fatalf("expected 2 weights, got %d", len(weights))
	}
	expected := []float64{0.8, 0.2}
	for i, w := range weights {
		if math.Abs(w-expected[i]) > 1e-12 {
			t.Errorf("weight %d: expected %f, got %f", i, expected[i], w)
		}
	}
}

func TestT900x332RiskParityWeights_OffDiagonal(t *testing.T) {
	cov := [][]float64{{2, 1}, {1, 2}}
	weights, err := T900x332RiskParityWeights(cov)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(weights) != 2 {
		t.Fatalf("expected 2 weights, got %d", len(weights))
	}
	// For this symmetric matrix the risk‑parity weights are equal.
	for _, w := range weights {
		if math.Abs(w-0.5) > 1e-12 {
			t.Errorf("expected weight 0.5, got %f", w)
		}
	}
}

func TestT900x332RiskParityWeights_NonSquare(t *testing.T) {
	cov := [][]float64{{1, 0, 0}, {0, 1, 0}}
	if _, err := T900x332RiskParityWeights(cov); err == nil {
		t.Error("expected error for non‑square matrix, got none")
	}
}

func TestT900x332RiskParityWeights_Singular(t *testing.T) {
	// rows are linearly dependent
	cov := [][]float64{{1, 2}, {2, 4}}
	if _, err := T900x332RiskParityWeights(cov); err == nil {
		t.Error("expected error for singular matrix, got none")
	}
}
