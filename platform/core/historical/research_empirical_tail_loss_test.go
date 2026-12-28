package historical

import (
	"math"
	"testing"
)

func F(t *testing.T, losses []float64, alpha float64, expect R165Result) {
	res, err := EmpiricalTailLoss(losses, alpha)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.N != expect.N || math.Abs(res.Alpha-expect.Alpha) > 1e-12 || math.Abs(res.VaR-expect.VaR) > 1e-12 || math.Abs(res.ES-expect.ES) > 1e-12 || math.Abs(res.TailMass-expect.TailMass) > 1e-12 {
		t.Fatalf("result mismatch\n got %+v\n exp %+v", res, expect)
	}
}

func TestEmpiricalTailLoss(t *testing.T) {
	// 1. Positive ascending
	F(t, []float64{1, 2, 3, 4, 5}, 0.8, R165Result{N: 5, Alpha: 0.8, VaR: 4, ES: 5, TailMass: 1})
	// 2. Ties, integer tail
	F(t, []float64{1, 2, 2, 3, 4}, 0.6, R165Result{N: 5, Alpha: 0.6, VaR: 2, ES: 3.5, TailMass: 2})
	// 3. Ties, fractional tail
	F(t, []float64{1, 2, 2, 3, 4}, 0.55, R165Result{N: 5, Alpha: 0.55, VaR: 2, ES: 3.3333333333333335, TailMass: 2.25})
	// 4. All negative
	F(t, []float64{-5, -4, -3, -2, -1}, 0.7, R165Result{N: 5, Alpha: 0.7, VaR: -2, ES: -1.3333333333333333, TailMass: 1.5})
	// 5. Constant losses
	F(t, []float64{5, 5, 5, 5}, 0.9, R165Result{N: 4, Alpha: 0.9, VaR: 5, ES: 5, TailMass: 0.4})
	// 6. Singleton
	F(t, []float64{10}, 0.5, R165Result{N: 1, Alpha: 0.5, VaR: 10, ES: 10, TailMass: 0.5})
}

func TestEmpiricalTailLossErrors(t *testing.T) {
	// Empty slice
	if _, err := EmpiricalTailLoss([]float64{}, 0.5); err == nil {
		t.Fatalf("expected error for empty slice")
	}
	// Invalid alpha
	if _, err := EmpiricalTailLoss([]float64{1}, 0); err == nil {
		t.Fatalf("expected error for alpha 0")
	}
	if _, err := EmpiricalTailLoss([]float64{1}, 1); err == nil {
		t.Fatalf("expected error for alpha 1")
	}
	// Nonfinite value
	if _, err := EmpiricalTailLoss([]float64{math.NaN()}, 0.5); err == nil {
		t.Fatalf("expected error for NaN")
	}
	if _, err := EmpiricalTailLoss([]float64{math.Inf(1)}, 0.5); err == nil {
		t.Fatalf("expected error for Inf")
	}
}
