package strategy

import "testing"

func TestKRAC074MarketSizeAndLiquidity(t *testing.T) {
	market := KRAC074MarketMetrics{Price: 100, Supply: 1_000_000, Volume: 10_000_000}
	cap, liquidity := KRAC074MarketSizeAndLiquidity(market)

	expectedCap := 100 * float64(1_000_000)
	if cap != expectedCap {
		t.Errorf("expected market cap %v, got %v", expectedCap, cap)
	}

	expectedLiquidity := float64(10_000_000) / expectedCap
	if liquidity != expectedLiquidity {
		t.Errorf("expected liquidity %v, got %v", expectedLiquidity, liquidity)
	}
}

func TestKRAC074MarketSizeAndLiquidityZeroCap(t *testing.T) {
	market := KRAC074MarketMetrics{Price: 100, Supply: 0, Volume: 10_000_000}
	cap, liquidity := KRAC074MarketSizeAndLiquidity(market)
	if cap != 0 {
		t.Errorf("expected market cap 0, got %v", cap)
	}
	if liquidity != 0 {
		t.Errorf("expected liquidity 0, got %v", liquidity)
	}
}
