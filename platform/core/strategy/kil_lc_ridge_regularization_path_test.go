package strategy

import (
	"math"
	"testing"
)

func TestKILLC07RidgePathValid(t *testing.T) {
	// Simple single‑feature linear data.
	X := [][]float64{{1}, {2}, {3}}
	y := []float64{1, 2, 3}
	lambdas := []float64{1, 2, 3}

	results, err := KILLC07RidgePath(X, y, lambdas)
	if err != nil {
		t.Fatalf("KILLC07RidgePath returned error: %v", err)
	}
	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}

	for _, r := range results {
		if r.Coeff == nil || len(r.Coeff) != 1 {
			t.Fatalf("coefficients nil or wrong length for lambda %v", r.Lambda)
		}
		if math.IsInf(r.Loss, 1) || math.IsNaN(r.Loss) {
			t.Fatalf("loss not finite for lambda %v", r.Lambda)
		}
	}

	best, err := KILLC07BestLambda(results)
	if err != nil {
		t.Fatalf("KILLC07BestLambda error: %v", err)
	}
	if math.Abs(best.Lambda-1) > 1e-12 {
		t.Fatalf("expected lambda 1 as best, got %v", best.Lambda)
	}

	// Reproducibility check.
	results2, _ := KILLC07RidgePath(X, y, lambdas)
	if len(results2) != len(results) {
		t.Fatalf("reproducibility mismatch length")
	}
	for i := range results {
		if math.Abs(results[i].Loss-results2[i].Loss) > 1e-12 {
			t.Fatalf("non‑deterministic loss for lambda %v", results[i].Lambda)
		}
	}
}

func TestKILLC07RidgePathInvalidLambda(t *testing.T) {
	X := [][]float64{{1}}
	y := []float64{1}
	lambdas := []float64{0, 1}
	if _, err := KILLC07RidgePath(X, y, lambdas); err == nil {
		t.Fatalf("expected error for zero lambda")
	}
}

func TestKILLC07RidgePathDuplicateLambda(t *testing.T) {
	X := [][]float64{{1}}
	y := []float64{1}
	lambdas := []float64{1, 1}
	if _, err := KILLC07RidgePath(X, y, lambdas); err == nil {
		t.Fatalf("expected error for duplicate lambda")
	}
}

func TestKILLC07RidgePathDimensionMismatch(t *testing.T) {
	X := [][]float64{{1, 0}}
	y := []float64{1}
	lambdas := []float64{1}
	if _, err := KILLC07RidgePath(X, y, lambdas); err == nil {
		t.Fatalf("expected error for feature/sample mismatch")
	}
}

func TestKILLC07RidgePathEmptyData(t *testing.T) {
	X := [][]float64{}
	y := []float64{}
	lambdas := []float64{1}
	if _, err := KILLC07RidgePath(X, y, lambdas); err == nil {
		t.Fatalf("expected error for empty data")
	}
}
