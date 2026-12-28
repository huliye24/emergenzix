package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KRAClassicC216 implements the Strategy interface for the C216 research.
// It currently provides a deterministic placeholder that does not generate any
// decisions. The implementation is intentionally minimal to satisfy the
// compilation and registry requirements for the C216 card.
//
// ID returns the strategy identifier used in the registry.
// Version returns the strategy version. Version 1 is used for the initial
// implementation of the research card.
// OnBar receives market context and a completed bar. The method always
// returns an empty slice of decisions, representing a no‑op strategy.

type KRAClassicC216 struct{}

func (s *KRAClassicC216) ID() string { return "C216" }

func (s *KRAClassicC216) Version() int { return 1 }

func (s *KRAClassicC216) OnBar(ctx Context, bar domain.Bar) []domain.Decision { return nil }
