package strategy

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

type KRAC082KRAClassicC082 struct {
	Step float64
}

func (k *KRAC082KRAClassicC082) c082Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// EvalSide applies symmetric profit-add logic: long adds on further rises,
// short adds on further declines, and adverse moves never add exposure.
func (k *KRAC082KRAClassicC082) EvalSide(bars []domain.Bar, side string, instrument string) *domain.Decision {
	if k == nil || k.Step <= 0 || !k.c082Finite(k.Step) || len(bars) < 2 {
		return nil
	}
	prev, last := bars[len(bars)-2].Close, bars[len(bars)-1].Close
	if prev <= 0 || last <= 0 || !k.c082Finite(prev) || !k.c082Finite(last) {
		return nil
	}
	change := last - prev
	switch side {
	case "long":
		if change < k.Step {
			return nil
		}
		return &domain.Decision{Kind: domain.DecisionEnter, Instrument: instrument, Side: domain.Long,
			RiskUSDT: 0, Confidence: 1, Reason: "C082 ProfitAddLong"}
	case "short":
		if -change < k.Step {
			return nil
		}
		return &domain.Decision{Kind: domain.DecisionEnter, Instrument: instrument, Side: domain.Short,
			RiskUSDT: 0, Confidence: 1, Reason: "C082 ProfitAddShort"}
	default:
		return nil
	}
}

func (k *KRAC082KRAClassicC082) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	return k.EvalSide(bars, "long", instrument)
}
