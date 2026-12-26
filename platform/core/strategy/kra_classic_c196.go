package strategy

import "math"

// Tick represents a simple market data point used by the C196 strategy
// for offline guard analysis. Only the fields required for volume and
// volatility calculations are exposed.
type Tick struct {
	Price  float64
	Volume int64
}

// KraClassicC196 is an isolated offline strategy that gates execution
// based on liquidity and instantaneous volatility. The strategy does not
// place trades; it only reports whether an order should be considered
// for downstream risk checks.
//
// The struct is intentionally empty so that the strategy can be used as a
// plain namespace of functions.
//
// It mirrors the pattern used by other strategy files in this repository.
// All methods are pure and free from side effects.

type KraClassicC196 struct{}

// shouldVolumePass returns true if the total traded volume in the slice
// exceeds the provided threshold.
func (k *KraClassicC196) shouldVolumePass(ticks []Tick, threshold int64) bool {
	var total int64
	for _, t := range ticks {
		total += t.Volume
	}
	return total > threshold
}

// shouldVolatilityPass returns true if the absolute return between any
// consecutive ticks exceeds the volatility threshold.
func (k *KraClassicC196) shouldVolatilityPass(ticks []Tick, threshold float64) bool {
	if len(ticks) < 2 {
		return false
	}
	for i := 1; i < len(ticks); i++ {
		r := (ticks[i].Price - ticks[i-1].Price) / ticks[i-1].Price
		if math.Abs(r) > threshold {
			return true
		}
	}
	return false
}

// ShouldExecute determines whether a trade should be allowed to proceed
// based on both volume and volatility gates. The function returns true
// only if BOTH gates pass.
func (k *KraClassicC196) ShouldExecute(ticks []Tick, volThreshold float64, volThresh int64) bool {
	if !k.shouldVolumePass(ticks, volThresh) {
		return false
	}
	if !k.shouldVolatilityPass(ticks, volThreshold) {
		return false
	}
	return true
}
