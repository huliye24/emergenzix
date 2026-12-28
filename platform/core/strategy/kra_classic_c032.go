package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KRAClassicC032 implements a simple quality minus junk strategy.
// It enters long when the close price exceeds the open price.
// The strategy is intentionally minimal for demonstration.

type T900x342KRAClassicC032 struct{}

func (k *T900x342KRAClassicC032) ID() string   { return "KRA-Classic-C032" }
func (k *T900x342KRAClassicC032) Version() int { return 1 }

func (k *T900x342KRAClassicC032) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	if bar.Close > bar.Open {
		return []domain.Decision{{
			Kind:       domain.DecisionEnter,
			Instrument: bar.Instrument,
			Side:       domain.Long,
			RiskUSDT:   1.0,
			Phase:      domain.PhaseSeed,
			Reason:     "quality take",
		}}
	}
	return nil
}
