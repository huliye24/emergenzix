package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KRAClassicC288 implements a minimal deterministic strategy that emits no decisions.
// It satisfies the Strategy interface but intentionally returns an empty slice for any bar.

type KRAClassicC288 struct{}

// ID returns the strategy identifier.
func (s *KRAClassicC288) ID() string { return "kra_classic_c288" }

// Version returns the strategy semantic version.
func (s *KRAClassicC288) Version() int { return 1 }

// OnBar implements the Strategy interface. No decisions are produced.
func (s *KRAClassicC288) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	return nil
}
