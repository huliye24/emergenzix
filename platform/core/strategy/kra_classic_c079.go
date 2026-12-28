package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KRAClassicC079 implements a simple strategy that reacts to significant
// on‑chain activity (approximated by high trade volume) coupled with a
// directional price move. It is intentionally lightweight and deterministic
// for offline research and testing.
//
// The strategy has a fixed ID and version to allow registry resolution.
//
// Decision logic:
// 1. If the bar has volume greater than ActivityThreshold (e.g. 1 000) and
//    the closing price has increased (or decreased) by at least
//    PriceMoveThreshold relative to the opening price, the strategy emits an
//    entry decision in the corresponding direction. Otherwise it returns no
//    decisions.
//
// This rule set is deliberately simple but demonstrates how to combine
// on‑chain activity metrics and market price data in a single evaluation.
//
// The strategy returns deterministic decisions independent of external state –
// suitable for isolated unit tests.

const (
	KRAC079ActivityThreshold  = 1000.0 // arbitrary volume threshold
	KRAC079PriceMoveThreshold = 0.01   // 1% price change
)

// KRAClassicC079 records no mutable state; the zero value is usable.
type KRAC079KRAClassicC079 struct{}

// ID returns the unique strategy identifier.
func (s *KRAC079KRAClassicC079) ID() string { return "kra_classic_c079" }

// Version returns the strategy version. Increment when logic changes.
func (s *KRAC079KRAClassicC079) Version() int { return 1 }

// OnBar evaluates a completed bar and produces decisions.
func (s *KRAC079KRAClassicC079) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	decisions := []domain.Decision{}
	if bar.Volume < KRAC079ActivityThreshold {
		return decisions
	}

	priceChange := (bar.Close - bar.Open) / bar.Open

	if priceChange > KRAC079PriceMoveThreshold {
		decisions = append(decisions, domain.Decision{
			Kind:       domain.DecisionEnter,
			Instrument: bar.Instrument,
			Side:       domain.Long,
			RiskUSDT:   0,
		})
	} else if priceChange < -KRAC079PriceMoveThreshold {
		decisions = append(decisions, domain.Decision{
			Kind:       domain.DecisionEnter,
			Instrument: bar.Instrument,
			Side:       domain.Short,
			RiskUSDT:   0,
		})
	}

	return decisions
}

// Ensure the type satisfies the Strategy interface.
var _ Strategy = &KRAC079KRAClassicC079{}
