//go:build unit

package historical

import (
	"math"
	"testing"
)

// helper to compare sum of shares
func sumShares(shares map[string]float64) float64 {
	sum := 0.0
	for _, v := range shares {
		sum += v
	}
	return sum
}

func approxEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestLiquidityShares_ShareConservation(t *testing.T) {
	trades := []R279Trade{{"A", "USD", 50}, {"B", "USD", 30}, {"C", "USD", 20}}
	res, err := LiquidityShares(trades)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !approxEqual(res["A"]["USD"], 0.5, 1e-9) || !approxEqual(res["B"]["USD"], 0.3, 1e-9) || !approxEqual(res["C"]["USD"], 0.2, 1e-9) {
		t.Fatalf("unexpected shares: %+v", res)
	}
	// Conservation
	sum := sumShares(map[string]float64{"A": res["A"]["USD"], "B": res["B"]["USD"], "C": res["C"]["USD"]})
	if !approxEqual(sum, 1.0, 1e-9) {
		t.Fatalf("share conservation failed, sum=%v", sum)
	}
}

func TestLiquidityShares_MultiCurrency(t *testing.T) {
	trades := []R279Trade{{"A", "USD", 50}, {"B", "USD", 50}, {"A", "EUR", 30}, {"B", "EUR", 70}}
	res, err := LiquidityShares(trades)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !approxEqual(res["A"]["USD"], 0.5, 1e-9) || !approxEqual(res["B"]["USD"], 0.5, 1e-9) || !approxEqual(res["A"]["EUR"], 0.3, 1e-9) || !approxEqual(res["B"]["EUR"], 0.7, 1e-9) {
		t.Fatalf("unexpected shares: %+v", res)
	}
}

func TestLiquidityShares_ZeroTotal(t *testing.T) {
	trades := []R279Trade{{"A", "USD", 0}, {"B", "USD", 0}}
	res, err := LiquidityShares(trades)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("expected empty result for zero total, got %v", res)
	}
}

func TestLiquidityShares_DuplicateCurrencies(t *testing.T) {
	trades := []R279Trade{{"A", "USD", 30}, {"A", "USD", 20}, {"B", "USD", 50}}
	res, err := LiquidityShares(trades)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !approxEqual(res["A"]["USD"], 50.0/100.0, 1e-9) || !approxEqual(res["B"]["USD"], 50.0/100.0, 1e-9) {
		t.Fatalf("unexpected shares: %+v", res)
	}
}

func TestLiquidityShares_ExtremeValues(t *testing.T) {
	large := float64(1e12)
	trades := []R279Trade{{"A", "USD", large}, {"B", "USD", large / 2}}
	res, err := LiquidityShares(trades)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedA := large / (large + large/2)
	expectedB := (large / 2) / (large + large/2)
	if !approxEqual(res["A"]["USD"], expectedA, 1e-9) || !approxEqual(res["B"]["USD"], expectedB, 1e-9) {
		t.Fatalf("unexpected shares: %+v", res)
	}
}

// End of file
