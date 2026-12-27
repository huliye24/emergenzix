package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KRAClassicC230 implements a simple reverse bearish bar strategy.
// It enters a long position when the current bar closes lower than its open,
// signalling a bearish bar, and interprets that as a reversal opportunity.
// The strategy uses a fixed risk of 1% of available equity.
// Note: This is a minimal illustrative implementation intended for
// deterministic offline testing.
type KRAClassicC230 struct{}

func (s *KRAClassicC230) ID() string   { return "kra_classic_c230" }
func (s *KRAClassicC230) Version() int { return 1 }

func (s *KRAClassicC230) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	// Detect a bearish bar: close lower than open.
	if bar.Close < bar.Open {
		risk := ctx.EquityUSDT * 0.01
		return []domain.Decision{{
			Kind:       domain.DecisionEnter,
			Instrument: bar.Instrument,
			Side:       domain.Long,
			RiskUSDT:   risk,
			Stop:       0,
			Reason:     "reverse of bearish bar",
			Confidence: 0.9,
		}}
	}
	return nil
}
