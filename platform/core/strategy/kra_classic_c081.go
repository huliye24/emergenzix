package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KRAClassicC081 implements a fixed risk budget strategy.
// It proposes a single entry decision based on caller‑supplied risk budget
// and stop‑loss distance, using the latest bar data. It validates input
// and enforces a capacity limit of 10% of the account equity.

type KRAC081KRAClassicC081 struct {
	riskUSDT         float64
	stopLossDistance float64
}

// NewKRAClassicC081 creates a new strategy with the given risk budget and
// stop‑loss distance.
func KRAC081NewKRAClassicC081(riskUSDT, stopLossDistance float64) *KRAC081KRAClassicC081 {
	return &KRAC081KRAClassicC081{riskUSDT: riskUSDT, stopLossDistance: stopLossDistance}
}

func (k *KRAC081KRAClassicC081) ID() string   { return "kra_classic_c081" }
func (k *KRAC081KRAClassicC081) Version() int { return 1 }

func (k *KRAC081KRAClassicC081) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	if k.riskUSDT <= 0 || k.stopLossDistance <= 0 {
		return []domain.Decision{}
	}
	if bar.Close <= 0 {
		return []domain.Decision{}
	}
	if ctx.EquityUSDT <= 0 {
		return []domain.Decision{}
	}
	if k.riskUSDT > 0.1*ctx.EquityUSDT {
		return []domain.Decision{}
	}
	side := domain.Flat
	if bar.Close > bar.Open {
		side = domain.Long
	} else if bar.Close < bar.Open {
		side = domain.Short
	} else {
		return []domain.Decision{}
	}
	var stop float64
	if side == domain.Long {
		stop = bar.Close - k.stopLossDistance
	} else {
		stop = bar.Close + k.stopLossDistance
	}
	decision := domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: bar.Instrument,
		Side:       side,
		RiskUSDT:   k.riskUSDT,
		Stop:       stop,
	}
	return []domain.Decision{decision}
}
