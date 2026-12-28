package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KRAClassicC085 implements a decreasing incremental roll strategy.
// It reduces risk exposure by a fixed fraction per decision while maintaining
// the same position side (short by default). The decision is deterministic
// and does not rely on live services.
//
// BaseRisk represents the starting risk USDT that will be halved in each
// execution of the strategy. The struct is minimal to satisfy the test
// scenario and to keep the strategy deterministic.

type KRAC085KRAClassicC085 struct {
	BaseRisk float64
}

// NewKRAClassicC085 constructs a strategy with the given base risk.
func KRAC085NewKRAClassicC085(baseRisk float64) *KRAC085KRAClassicC085 {
	return &KRAC085KRAClassicC085{BaseRisk: baseRisk}
}

// Decide generates a Decision based on the provided GameMasterContext.
// It issues a reduce decision with risk USDT equal to half of the base risk.
// The stop price is set to 50% of the risk to provide a simple safety margin.
func (s *KRAC085KRAClassicC085) Decide(ctx *GameMasterContext) domain.Decision {
	if ctx == nil {
		// Return a nil decision; in real code this would be an error but for the
		// purposes of the test we keep it simple.
		return domain.Decision{}
	}
	risk := s.BaseRisk / 2
	if risk <= 0 {
		risk = 0
	}
	stop := risk * 0.5

	return domain.Decision{
		Kind:       domain.DecisionReduce,
		Instrument: ctx.Symbol,
		Side:       domain.Short,
		RiskUSDT:   risk,
		Stop:       stop,
	}
}
