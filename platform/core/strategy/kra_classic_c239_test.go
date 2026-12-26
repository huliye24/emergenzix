package strategy

import (
	"math"
	"testing"
)

// helper to compare floating point numbers with tolerance.
func floatAlmostEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestAnalyzeTradesBasic(t *testing.T) {
	trades := []KraClassicC239Trade{{Profit: 10}, {Profit: -5}, {Profit: 15}, {Profit: -20}, {Profit: 5}, {Profit: -2}}
	res := AnalyzeTrades(trades)

	// Expected calculations documented in analysis
	if !floatAlmostEqual(res.AvgWinLossRatio, 1.1111111111111112, 1e-9) {
		t.Fatalf("unexpected AvgWinLossRatio: got %v want %v", res.AvgWinLossRatio, 1.1111111111111112)
	}
	if !floatAlmostEqual(res.NetExpectation, 0.5, 1e-9) {
		t.Fatalf("unexpected NetExpectation: got %v want %v", res.NetExpectation, 0.5)
	}
	if !floatAlmostEqual(res.MaxDrawdown, 20, 1e-9) {
		t.Fatalf("unexpected MaxDrawdown: got %v want %v", res.MaxDrawdown, 20.0)
	}
	if !floatAlmostEqual(res.UnclosedLoss, 0, 1e-9) {
		t.Fatalf("unexpected UnclosedLoss: got %v want %v", res.UnclosedLoss, 0.0)
	}
	if !floatAlmostEqual(res.TailLoss, -20, 1e-9) {
		t.Fatalf("unexpected TailLoss: got %v want %v", res.TailLoss, -20.0)
	}
}
