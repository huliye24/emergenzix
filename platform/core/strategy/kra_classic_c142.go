package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// ClassicC142 implements a minimal proof‑of‑concept strategy that
// records cumulative trading cost. It is intentionally simple to allow
// deterministic, offline testing.

type KRAC142ClassicC142 struct{}

func (s *KRAC142ClassicC142) ID() string   { return "c142" }
func (s *KRAC142ClassicC142) Version() int { return 1 }
func (s *KRAC142ClassicC142) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	// No trading logic – this strategy is a placeholder for ledger
	// aggregation used only in offline diagnostics.
	return nil
}
