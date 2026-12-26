package strategy

import "testing"

func TestResonance_SameSupport(t *testing.T) {
	weekly := []float64{1.05, 1.07, 1.04, 1.06, 1.05, 1.08, 1.05}
	daily := []float64{1.05, 1.06, 1.04, 1.04, 1.05}

	if !Resonance(weekly, daily, 0.01) {
		t.Fatalf("expected resonance when supports match within tolerance")
	}
}

func TestResonance_DifferentSupport(t *testing.T) {
	weekly := []float64{1.10, 1.12, 1.11, 1.09, 1.13, 1.14}
	daily := []float64{1.00, 1.02, 1.01, 1.03}

	if Resonance(weekly, daily, 0.01) {
		t.Fatalf("expected no resonance when supports differ more than tolerance")
	}
}

func TestResonance_EmptySlices(t *testing.T) {
	if Resonance(nil, nil, 0.01) {
		t.Fatalf("expected false for empty slices")
	}
}

func TestResonance_NegativeTolerance(t *testing.T) {
	weekly := []float64{1.05}
	daily := []float64{1.05}

	if Resonance(weekly, daily, -0.01) {
		t.Fatalf("expected false for negative tolerance")
	}
}
