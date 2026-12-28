package strategy

// MarketMetrics holds input data required to compute market size and
// liquidity factor for a cryptocurrency.
//
// Price is the current market price in USD. Supply is the circulating
// supply of the asset. Volume is the 24‑hour trading volume in USD.
// The struct intentionally contains minimal fields to keep the helper
// lightweight for unit tests and production usage.
//
// Example:
//   market := MarketMetrics{Price: 1125.5, Supply: 2_000_000, Volume: 4_000_0000}
//   cap, liquidity := MarketSizeAndLiquidity(market)
//
// The returned liquidity is volume / marketCap. It guarantees to
// return 0 when marketCap is zero to avoid divide‑by‑zero.
//
// Note: No external dependencies are imported.
// Author: Codex Assistant

import "math"

// MarketMetrics holds input data for a cryptocurrency.
// Prices and volumes are expressed in USD; supply is in coin units.
// This type is deliberately minimal to avoid pull‑in effects.
// It is exported for use in tests and in the strategy package.
//
// Ref: https://github.com/huliye24/emergenzix/issues/388
//
// Author: Codex Assistant

type KRAC074MarketMetrics struct {
	Price  float64
	Supply float64
	Volume float64
}

// MarketSizeAndLiquidity calculates the market capitalization and a
// liquidity factor defined as 24‑hour volume divided by market
// capitalization. It is pure and deterministic.
//
// When either Price or Supply is zero the marketCap is zero and the
// liquidity is returned as zero. The math.IsNaN guard avoids returning
// NaN for ineligible inputs.
func KRAC074MarketSizeAndLiquidity(m KRAC074MarketMetrics) (marketCap, liquidity float64) {
	marketCap = m.Price * m.Supply
	if math.IsNaN(marketCap) || marketCap == 0 {
		return 0, 0
	}
	if m.Volume != 0 {
		liquidity = m.Volume / marketCap
	} else {
		liquidity = 0
	}
	return marketCap, liquidity
}
