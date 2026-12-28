package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// C300Strategy implements a placeholder strategy for JJ Simon 体系综合复验.
// It returns no decisions, serving as a minimal compliance example.

type C300Strategy struct{}

func (C300Strategy) ID() string { return "c300" }
func (C300Strategy) Version() int { return 1 }
func (C300Strategy) OnBar(ctx Context, bar domain.Bar) []domain.Decision { return nil }
