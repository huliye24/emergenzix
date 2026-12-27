package strategy

import (
	"math"
	"testing"
)

func kilev07ApproxEquals(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestKILEV07ComputeSharpe_MeanStd(t *testing.T) {
	returns := []float64{1, 2, 3, 4, 5}
	res := KILEV07ComputeSharpe(returns, nil)
	if res.IsUnknown {
		t.Fatalf("expected known evidence, got unknown: %s", res.Reason)
	}
	if !kilev07ApproxEquals(res.MeanExcess, 3.0, 1e-12) {
		t.Errorf("mean expected 3.0 got %f", res.MeanExcess)
	}
	expectedStd := math.Sqrt(10.0 / 4.0)
	if !kilev07ApproxEquals(res.StdExcess, expectedStd, 1e-12) {
		t.Errorf("std expected %f got %f", expectedStd, res.StdExcess)
	}
	expectedSharpe := 3.0 / expectedStd
	if !kilev07ApproxEquals(res.SharpeRatio, expectedSharpe, 1e-12) {
		t.Errorf("sharpe expected %f got %f", expectedSharpe, res.SharpeRatio)
	}
}

func TestKILEV07ComputeSharpe_ZeroVariance(t *testing.T) {
	returns := []float64{2, 2, 2}
	res := KILEV07ComputeSharpe(returns, nil)
	if !res.IsUnknown {
		t.Fatalf("expected unknown due to zero variance, got %v", res)
	}
	if res.Reason != "zero variance" {
		t.Errorf("expected reason 'zero variance', got '%s'", res.Reason)
	}
}

func TestKILEV07ComputeSharpe_MissingRiskFree(t *testing.T) {
	returns := []float64{1, 2, 3}
	riskFree := []float64{0.5, 0.5}
	res := KILEV07ComputeSharpe(returns, riskFree)
	if res.IsUnknown {
		t.Fatalf("expected known evidence with truncated risk free, got unknown: %s", res.Reason)
	}
	// Consider first two points only
	if !kilev07ApproxEquals(res.MeanExcess, (1-0.5+2-0.5)/2.0, 1e-12) {
		t.Errorf("mean wrong %f", res.MeanExcess)
	}
}

func TestKILEV07ComputeSharpe_NonfiniteInput(t *testing.T) {
	returns := []float64{math.NaN()}
	res := KILEV07ComputeSharpe(returns, nil)
	if !res.IsUnknown {
		t.Fatalf("expected unknown due to non-finite input, got %v", res)
	}
	if res.Reason != "non‑finite input" {
		t.Errorf("wrong reason: %s", res.Reason)
	}
}

func TestKILEV07ComputeSharpe_InsufficientData(t *testing.T) {
	returns := []float64{5}
	res := KILEV07ComputeSharpe(returns, nil)
	if !res.IsUnknown {
		t.Fatalf("expected unknown due to insufficient data, got %v", res)
	}
	if res.Reason != "insufficient data" {
		t.Errorf("wrong reason: %s", res.Reason)
	}
}
