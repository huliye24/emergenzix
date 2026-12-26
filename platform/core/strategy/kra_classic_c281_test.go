package strategy

import (
	"math"
	"testing"
)

func TestTradeResultRatio(t *testing.T) {
	tests := []struct {
		tr     KraClassicC281TradeResult
		expect float64
	}{
		{KraClassicC281TradeResult{Profit: 100, Loss: 50}, 2},
		{KraClassicC281TradeResult{Profit: 50, Loss: 100}, 0.5},
		{KraClassicC281TradeResult{Profit: 0, Loss: 10}, 0},
		{KraClassicC281TradeResult{Profit: -10, Loss: 10}, -1},
		{KraClassicC281TradeResult{Profit: 100, Loss: 0}, math.Inf(1)},
		{KraClassicC281TradeResult{Profit: -10, Loss: 0}, math.Inf(-1)},
		{KraClassicC281TradeResult{Profit: 0, Loss: 0}, 0},
	}
	for _, tc := range tests {
		if r := tc.tr.Ratio(); r != tc.expect {
			// Handle infinities comparison
			if !math.IsInf(r, 1) && !math.IsInf(r, -1) {
				t.Errorf("Ratio for %v = %v, want %v", tc.tr, r, tc.expect)
			}
		}
	}
}

func TestFilterPnLDistribution(t *testing.T) {
	trades := []KraClassicC281TradeResult{
		// ratio 1,1,2,0,-0.5,Inf
		ConstructTradeResult(5, 5),   // 1
		ConstructTradeResult(10, 10), // 1
		ConstructTradeResult(20, 10), // 2
		ConstructTradeResult(0, 10),  // 0
		ConstructTradeResult(-5, 10), // -0.5
		ConstructTradeResult(100, 0), // Inf
	}

	// minRatio 1 => keep ratio>=1, includes infinite
	got := FilterPnLDistribution(trades, 1)
	want := []KraClassicC281TradeResult{
		ConstructTradeResult(5, 5),
		ConstructTradeResult(10, 10),
		ConstructTradeResult(20, 10),
		ConstructTradeResult(100, 0),
	}
	if len(got) != len(want) {
		t.Fatalf("expected %d trades, got %d", len(want), len(got))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("trade %d mismatch: got %v, want %v", i, got[i], want[i])
		}
	}

	// minRatio Inf => only infinite ratios
	gotInf := FilterPnLDistribution(trades, math.Inf(1))
	if len(gotInf) != 1 || gotInf[0] != ConstructTradeResult(100, 0) {
		t.Fatalf("expected only infinite trade, got %v", gotInf)
	}
}

func TestDistributionStats(t *testing.T) {
	trades := []KraClassicC281TradeResult{
		ConstructTradeResult(10, 10), // ratio 1
		ConstructTradeResult(20, 10), // 2
		ConstructTradeResult(-5, 10), // -0.5
	}
	total, mean := DistributionStats(trades)
	if total != 3 {
		t.Fatalf("total count mismatch: %d", total)
	}
	expectedMean := (1.0 + 2.0 - 0.5) / 3.0
	if mean != expectedMean {
		t.Fatalf("mean ratio mismatch: got %v, want %v", mean, expectedMean)
	}
}
