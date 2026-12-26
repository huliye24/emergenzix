package historical

import (
	"math"
	"testing"
)

// helper to compare floats with tolerance.
func approxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestCRPSConstantPrediction(t *testing.T) {
	pred := []float64{5, 5, 5}
	obs := 5.0
	score, err := CRPS(pred, obs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !approxEqual(score, 0, 1e-12) {
		t.Fatalf("expected 0, got %f", score)
	}

	obs2 := 7.0
	score2, err := CRPS(pred, obs2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !approxEqual(score2, 2, 1e-12) {
		t.Fatalf("expected 2, got %f", score2)
	}
}

func TestCRPSTwoSamples(t *testing.T) {
	pred := []float64{5, 7}
	obs := 6.0
	score, err := CRPS(pred, obs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !approxEqual(score, 0.5, 1e-12) {
		t.Fatalf("expected 0.5, got %f", score)
	}
}

func TestCRPSInvalidInput(t *testing.T) {
	_, err := CRPS(nil, 1)
	if err == nil {
		t.Fatal("expected error for empty samples")
	}
	_, err = CRPS([]float64{1, 2}, math.NaN())
	if err == nil {
		t.Fatal("expected error for NaN observation")
	}
	_, err = CRPS([]float64{1, math.Inf(1)}, 0)
	if err == nil {
		t.Fatal("expected error for infinite sample")
	}
}

func TestCRPSDynamics(t *testing.T) {
	// Randomly generated values cannot be verified exactly; we just ensure non‑negative.
	pred := []float64{-3, 0, 2, 10}
	obs := 1.5
	score, err := CRPS(pred, obs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if score < 0 {
		t.Fatalf("CRPS must be non‑negative, got %f", score)
	}
}
