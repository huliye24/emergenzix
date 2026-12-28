package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KraClassicC070 implements a simple strategy for stablecoin de‑peg.
// It exits positions when equity falls below a configured threshold.
//
// The strategy is intentionally minimal to enable offline testing of the
// hypothesis.

type KRAC070KraClassicC070 struct {
	threshold float64
}

// NewKraClassicC070 creates a new strategy with the given collateral threshold.
func KRAC070NewKraClassicC070(threshold float64) *KRAC070KraClassicC070 {
	return &KRAC070KraClassicC070{threshold: threshold}
}

func (k *KRAC070KraClassicC070) ID() string { return "kra_classic_c070" }

func (k *KRAC070KraClassicC070) Version() int { return 1 }

func (k *KRAC070KraClassicC070) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	decisions := []domain.Decision{}
	if ctx.EquityUSDT < k.threshold {
		decisions = append(decisions, domain.Decision{
			Kind:       domain.DecisionExit,
			Instrument: bar.Instrument,
			Side:       domain.Flat,
			RiskUSDT:   0,
			Stop:       0,
			Reason:     "collateral below threshold",
		})
	}
	return decisions
}
