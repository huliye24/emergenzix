package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KRAClassicC065 implements a placeholder perpetual/future term structure strategy.
// It follows the convention for classic KRA strategies.
// Current implementation simply returns no decisions.

type KRAC065KRAClassicC065 struct{}

func (k KRAC065KRAClassicC065) ID() string   { return "cla_c065" }
func (k KRAC065KRAClassicC065) Version() int { return 1 }

func (k KRAC065KRAClassicC065) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	// Placeholder: no logic yet.
	return nil
}
