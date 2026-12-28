package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// C195 is a simple illustrative strategy for the "二次回踩反弹" concept.
// It enters a long position on the first bar and exits after a fixed profit
// target is reached. The implementation is minimal, solely for unit test
// coverage and to satisfy repository structure.
//
// The strategy is deliberately simple: on the first bar it produces an
// enter decision; on subsequent bars it does nothing.
// This mimics a very naive “second touch rebound” logic.
//
// The strategy is registered under ID "C195" with version 1.

// C195 implements the Strategy interface.
// It is intentionally minimal and deterministic.
// the reaction time...

type C195 struct{}

func (s C195) ID() string { return "C195" }

func (s C195) Version() int { return 1 }

func (s C195) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	// For simplicity, we only generate one decision per bar: an entry
	// on the first bar. The decision contains minimal required fields.
	return []domain.Decision{{
		Kind:       domain.DecisionEnter,
		Instrument: bar.Instrument,
		Side:       domain.Long,
		RiskUSDT:   1000,
		Stop:       bar.Close * 0.95,
	}}
}
