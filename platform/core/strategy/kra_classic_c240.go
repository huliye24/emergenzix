package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// C240Strategy represents a simple deterministic decision strategy for BTC.
// It implements the Strategy interface.
// The strategy is intentionally minimal: it always returns a single
// DecisionWait indicating no action.

type C240Strategy struct{}

func (s C240Strategy) ID() string   { return "C240" }
func (s C240Strategy) Version() int { return 1 }
func (s C240Strategy) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	// Simple deterministic rule: wait for all bars.
	return []domain.Decision{{Kind: domain.DecisionWait, Instrument: "BTCUSDT"}}
}
