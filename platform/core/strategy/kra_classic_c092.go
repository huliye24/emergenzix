package strategy

import "math"

// ClassicC092 implements the jump stop loss pressure strategy.
// RiskLimit represents the maximum tolerated loss percent from the trigger price.
// The strategy considers a loss over RiskLimit as excessive.
// Absolute difference is used for both bullish and bearish jumps.
// This implementation is deterministic and suitable for offline testing.

type KRAC092ClassicC092 struct {
	// RiskLimit is the maximum loss percent (e.g. 0.02 for 2%).
	RiskLimit float64
}

// ExcessiveLoss reports whether the simulated trade price has exceeded the
// planned risk relative to the trigger price. It returns the absolute loss
// and a boolean indicating if that loss is greater than RiskLimit.
func (s *KRAC092ClassicC092) ExcessiveLoss(triggerPrice, tradePrice float64) (loss float64, excessive bool) {
	loss = math.Abs(triggerPrice - tradePrice)
	// Use a small epsilon to mitigate floating point precision issues.
	const epsilon = 1e-12
	excessive = loss > s.RiskLimit+epsilon
	return
}

// InRange reports whether a trade price is within the acceptable loss range.
func (s *KRAC092ClassicC092) InRange(triggerPrice, tradePrice float64) bool {
	_, excessive := s.ExcessiveLoss(triggerPrice, tradePrice)
	return !excessive
}
