package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KRAClassicC159 implements a high‐liquidity weight asset selection strategy.
// It generates an enter decision for a predefined set of instruments when
// liquidity metrics exceed a threshold. The risk allocation is proportional
// to the measured volume relative to the threshold.
//
// Note: This is a lightweight offline research implementation. It does not
// persist state and is stateless.

type KRAC159C159Context struct {
	EquityUSDT float64
}

type KRAC159KRAClassicC159 struct{}

// ID returns the strategy identifier.
func (s *KRAC159KRAClassicC159) ID() string { return "C159" }

// Version returns the strategy version.
func (s *KRAC159KRAClassicC159) Version() int { return 1 }

// OnBar analyzes a market bar and returns a slice of decisions.
func (s *KRAC159KRAClassicC159) OnBar(ctx KRAC159C159Context, bar domain.Bar) []domain.Decision {
	var decisions []domain.Decision
	// Only evaluate a predefined set of instruments.
	allowed := map[string]struct{}{"BTCUSDT": {}, "ETHUSDT": {}}
	if _, ok := allowed[bar.Instrument]; !ok {
		return decisions
	}
	// Volume threshold – a constant for the offline test.
	const volumeThreshold = 1_000_000.0
	// Weight is the fraction of liquidity relative to threshold, capped at 1.
	weight := bar.Volume / volumeThreshold
	if weight > 1 {
		weight = 1
	}
	if weight >= 0.1 { // only act when liquidity is at least 10% of threshold
		riskUSDT := ctx.EquityUSDT * weight * 0.01 // 1% of equity scaled by weight
		dec := domain.Decision{
			Kind:       domain.DecisionEnter,
			Instrument: bar.Instrument,
			Side:       domain.Long,
			RiskUSDT:   riskUSDT,
		}
		decisions = append(decisions, dec)
	}
	return decisions
}
