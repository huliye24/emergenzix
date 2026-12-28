package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KRAClassicC051 implements a Dow Theory double market confirmation strategy.
// It produces deterministic trend‑confirmation decisions based solely on the
// open and close of the current bar.
// The strategy is intentionally minimal for offline testing purposes.

type T900x365KRAClassicC051 struct{}

func (T900x365KRAClassicC051) ID() string   { return "C051" }
func (T900x365KRAClassicC051) Version() int { return 1 }

func (T900x365KRAClassicC051) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	decisions := []domain.Decision{}

	if bar.Close > bar.Open {
		decisions = append(decisions, domain.Decision{
			Kind:       domain.DecisionEnter,
			Instrument: bar.Instrument,
			Side:       domain.Long,
			RiskUSDT:   1.0,
			Phase:      domain.PhaseValidation,
			Reason:     "trend up",
		})
	} else if bar.Close < bar.Open {
		decisions = append(decisions, domain.Decision{
			Kind:       domain.DecisionEnter,
			Instrument: bar.Instrument,
			Side:       domain.Short,
			RiskUSDT:   1.0,
			Phase:      domain.PhaseValidation,
			Reason:     "trend down",
		})
	}

	return decisions
}
