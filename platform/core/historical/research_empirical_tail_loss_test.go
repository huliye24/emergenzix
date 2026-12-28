package historical

import (
	"math"
	"testing"
)

func T900x165F(t *testing.T, losses []float64, alpha float64, expect T900x165Result) {
	res, err := T900x165EmpiricalTailLoss(losses, alpha)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.N != expect.N || math.Abs(res.Alpha-expect.Alpha) > 1e-12 || math.Abs(res.VaR-expect.VaR) > 1e-12 || math.Abs(res.ES-expect.ES) > 1e-12 || math.Abs(res.TailMass-expect.TailMass) > 1e-12 {
		t.Fatalf("result mismatch\n got %+v\n exp %+v", res, expect)
	}
}

func TestT900x165EmpiricalTailLoss(t *testing.T) {
	// 1. Positive ascending
	T900x165F(t, []float64{1, 2, 3, 4, 5}, 0.8, T900x165Result{N: 5, Alpha: 0.8, VaR: 4, ES: 5, TailMass: 1})
	// 2. Ties, integer tail
	T900x165F(t, []float64{1, 2, 2, 3, 4}, 0.6, T900x165Result{N: 5, Alpha: 0.6, VaR: 2, ES: 3.5, TailMass: 2})
	// 3. Ties, fractional tail
	T900x165F(t, []float64{1, 2, 2, 3, 4}, 0.55, T900x165Result{N: 5, Alpha: 0.55, VaR: 2, ES: 3.3333333333333335, TailMass: 2.25})
	// 4. All negative
	T900x165F(t, []float64{-5, -4, -3, -2, -1}, 0.7, T900x165Result{N: 5, Alpha: 0.7, VaR: -2, ES: -1.3333333333333333, TailMass: 1.5})
	// 5. Constant losses
	T900x165F(t, []float64{5, 5, 5, 5}, 0.9, T900x165Result{N: 4, Alpha: 0.9, VaR: 5, ES: 5, TailMass: 0.4})
	// 6. Singleton
	T900x165F(t, []float64{10}, 0.5, T900x165Result{N: 1, Alpha: 0.5, VaR: 10, ES: 10, TailMass: 0.5})
}

func TestT900x165EmpiricalTailLossErrors(t *testing.T) {
	// Empty slice
	if _, err := T900x165EmpiricalTailLoss([]float64{}, 0.5); err == nil {
		t.Fatalf("expected error for empty slice")
	}
	// Invalid alpha
	if _, err := T900x165EmpiricalTailLoss([]float64{1}, 0); err == nil {
		t.Fatalf("expected error for alpha 0")
	}
	if _, err := T900x165EmpiricalTailLoss([]float64{1}, 1); err == nil {
		t.Fatalf("expected error for alpha 1")
	}
	// Nonfinite value
	if _, err := T900x165EmpiricalTailLoss([]float64{math.NaN()}, 0.5); err == nil {
		t.Fatalf("expected error for NaN")
	}
	if _, err := T900x165EmpiricalTailLoss([]float64{math.Inf(1)}, 0.5); err == nil {
		t.Fatalf("expected error for Inf")
	}
}

func TestT900x165ExtremeTail(t *testing.T) {
	r, e := T900x165EmpiricalTailLoss([]float64{math.MaxFloat64, math.MaxFloat64, math.MaxFloat64}, .25)
	if e != nil || r.ES != math.MaxFloat64 {
		t.Fatal(r, e)
	}
	r, e = T900x165EmpiricalTailLoss([]float64{math.SmallestNonzeroFloat64}, .75)
	if e != nil || r.ES != math.SmallestNonzeroFloat64 {
		t.Fatal(r, e)
	}
}

func TestT900x165BoundaryAndBudget(t *testing.T) {
	a := []float64{5, 1, 4, 2, 3}
	r, e := T900x165EmpiricalTailLoss(a, .8)
	if e != nil || r.VaR != 4 || r.ES != 5 || r.TailMass != 1 || a[0] != 5 || a[1] != 1 {
		t.Fatal(r, e, a)
	}
	r, e = T900x165EmpiricalTailLoss(a, math.Nextafter(.8, 1))
	if e != nil || r.VaR != 5 || r.ES != 5 || r.TailMass >= 1 {
		t.Fatal(r, e)
	}
	if _, e = T900x165EmpiricalTailLoss(a, math.NaN()); e == nil {
		t.Fatal("NaN alpha")
	}
	if _, e = T900x165EmpiricalTailLoss(make([]float64, T900x165MaxSamples+1), .5); e == nil {
		t.Fatal("unbounded sample")
	}
	// Exact cancellation: worst 3 of 4? all four with a fractional negative
	// boundary, preserving a very small but representable residual.
	r, e = T900x165EmpiricalTailLoss([]float64{-math.MaxFloat64, -1, 1, math.MaxFloat64}, .5)
	if e != nil || r.ES != math.MaxFloat64/2 {
		t.Fatal(r, e)
	}
}
