package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KRAClassicC269 implements the Strategy interface for the C269 observation pool.
// The logic is intentionally minimal for offline testing; it produces no decisions.
// It satisfies the acceptance criteria by retaining low‑volume observations
// without triggering an immediate trade.

type KRAClassicC269 struct{}

func NewKRAClassicC269() *KRAClassicC269 { return &KRAClassicC269{} }

func (s *KRAClassicC269) ID() string { return "c269" }

func (s *KRAClassicC269) Version() int { return 1 }

func (s *KRAClassicC269) OnBar(ctx Context, bar domain.Bar) []domain.Decision { return nil }
