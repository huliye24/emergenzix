package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// C271Strategy implements the "two support rebound" pattern (KRA Classic C271).
// It watches price bars for a breach of a support level followed by two
// subsequent rebounds that reach the support level again. When the second
// rebound happens the strategy emits an enter decision.
//
// The strategy is intentionally lightweight and deterministic.
//
// The check is purely bar‑based; it does not consider order size, risk, or
// position state. The support is supplied at construction time.
//
// States:
// 0 – waiting for support breach.
// 1 – first rebound pending.
// 2 – second rebound pending.
//
// After a successful two‑rebound sequence the state resets to 0 so new
// cycles can begin.
//
// This implementation does not depend on any external libraries beyond
// the standard library.

type C271Strategy struct {
	support float64
	state   int
}

// NewC271Strategy creates a new strategy with the given support level.
// A support of zero or negative value is considered invalid and will
// cause the strategy to never generate a decision.
func NewC271Strategy(support float64) *C271Strategy {
	return &C271Strategy{support: support, state: 0}
}

func (s *C271Strategy) ID() string   { return "kra_classic_c271" }
func (s *C271Strategy) Version() int { return 1 }

// OnBar processes a new market bar and may produce decisions.
type C271Context struct {
	Instrument string
	NowMs      int64
	EquityUSDT float64
}

func (s *C271Strategy) OnBar(ctx C271Context, bar domain.Bar) []domain.Decision {
	decisions := make([]domain.Decision, 0, 1)
	// Validate support.
	if s.support <= 0 {
		return decisions
	}
	switch s.state {
	case 0: // waiting for breach
		if bar.Low <= s.support {
			// Support breached.
			s.state = 1
		}
	case 1: // first rebound pending
		if bar.High >= s.support {
			// First rebound achieved.
			s.state = 2
		}
	case 2: // second rebound pending
		if bar.High >= s.support {
			// Second rebound achieved – emit decision.
			decisions = append(decisions, domain.Decision{
				Kind:       domain.DecisionEnter,
				Instrument: bar.Instrument,
				Side:       domain.Long,
				RiskUSDT:   0, // risk handled elsewhere.
				Stop:       0,
				Phase:      domain.PhaseSeed,
				Reason:     "two support rebounds",
			})
			// Reset for next cycle.
			s.state = 0
		}
	}
	return decisions
}
