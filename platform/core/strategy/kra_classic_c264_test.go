package strategy

import (
	"math"
	"testing"
)

// helper to compare float64 with relative tolerance
func approxEqual(a, b, eps float64) bool {
	if a == b {
		return true
	}
	diff := math.Abs(a - b)
	max := math.Max(math.Abs(a), math.Abs(b))
	return diff <= eps*max
}

func TestKRAClassicC264_AllPositive(t *testing.T) {
	sim, err := New(1000, 0.05, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// sequence of positive returns
	returns := []float64{0.1, 0.2, 0.05}
	res := sim.Evaluate(returns)

	// Expect no drawdown
	if res.MaxDrawdown != 0 {
		t.Errorf("expected zero drawdown, got %.6f", res.MaxDrawdown)
	}
	// Compute expected final equity manually
	equity := 1000.0
	for _, r := range returns {
		risk := equity * 0.05
		equity += risk * r
	}
	if !approxEqual(res.FinalEquity, equity, 1e-6) {
		t.Fatalf("unexpected final equity: got %f, want %f", res.FinalEquity, equity)
	}
}

func TestKRAClassicC264_AllNegative(t *testing.T) {
	sim, err := New(1000, 0.05, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	returns := []float64{-0.1, -0.2, -0.05}
	res := sim.Evaluate(returns)

	// Final equity
	equity := 1000.0
	for _, r := range returns {
		risk := equity * 0.05
		equity += risk * r
	}
	if !approxEqual(res.FinalEquity, equity, 1e-6) {
		t.Fatalf("unexpected final equity: got %f, want %f", res.FinalEquity, equity)
	}

	// Expected max drawdown fraction
	// Peak is initial 1000, equity decreases each step, so max drawdown is at final equity
	expectedDD := (1000.0 - equity) / 1000.0
	if !approxEqual(res.MaxDrawdown, expectedDD, 1e-6) {
		t.Fatalf("unexpected max drawdown: got %f, want %f", res.MaxDrawdown, expectedDD)
	}
}

func TestKRAClassicC264_MixedReturns(t *testing.T) {
	sim, err := New(500, 0.1, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	returns := []float64{0.05, -0.04, 0.02, -0.03}
	res := sim.Evaluate(returns)

	// Compute expected final equity manually
	equity := 500.0
	peak := equity
	maxDD := 0.0
	for _, r := range returns {
		risk := equity * 0.1
		equity += risk * r
		if equity > peak {
			peak = equity
		}
		dd := peak - equity
		if dd > maxDD {
			maxDD = dd
		}
	}
	expectedDD := maxDD / peak
	if !approxEqual(res.FinalEquity, equity, 1e-6) {
		t.Fatalf("Final equity mismatch: got %f, want %f", res.FinalEquity, equity)
	}
	if !approxEqual(res.MaxDrawdown, expectedDD, 1e-6) {
		t.Fatalf("MaxDrawdown mismatch: got %f, want %f", res.MaxDrawdown, expectedDD)
	}
}

// Test that rejection flag in New works
func TestKRAClassicC264_NewInvalid(t *testing.T) {
	if _, err := New(-100, 0.05, true); err == nil {
		t.Errorf("expected error for negative capital")
	}
	if _, err := New(100, 0.0, true); err == nil {
		t.Errorf("expected error for zero risk limit")
	}
	if _, err := New(100, 1.0, true); err == nil {
		t.Errorf("expected error for risk limit >=1")
	}
}
