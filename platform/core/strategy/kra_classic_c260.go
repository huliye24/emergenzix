package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// c260 implements the "强趋势分批收益回收" strategy.
// It is intentionally simple for offline research: on each bar it issues a
// single exit decision.
type c260 struct{}

// ID returns the strategy's identifier.
func (s *c260) ID() string { return "c260" }

// Version returns the strategy version.
func (s *c260) Version() int { return 1 }

// OnBar processes a market bar and returns decisions.
// For this simplified template, it always issues a single exit decision.
func (s *c260) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	return []domain.Decision{
		{
			Kind:       domain.DecisionExit,
			Instrument: bar.Instrument,
			Side:       domain.Long,
			RiskUSDT:   0,
			Stop:       0,
		},
	}
}
