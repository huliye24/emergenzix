package strategy

import (
    "fmt"
    "github.com/huliye24/emergenzix/platform/core/domain"
)

// ClassicC041Strategy implements the classic positive‑feedback trader model
// for testable offline research. It keeps a simple historical context of
// closing prices and signals a single entry decision when momentum
// exceeds a threshold. The strategy is intentionally lightweight to stay
// deterministic for unit tests.
//
// ID returns the strategy identifier expected by the registry.
// Version is hard‑coded to 1 for this first iteration.
//
// OnBar consumes a market bar and returns a slice of decisions according
// to a 0.5% price change threshold: a net increase triggers a long
// entry, a net decrease triggers a short entry, otherwise the strategy
// waits.
//
// The behavior is deterministic and stateless across deployments.
// It only retains the last closing price to compute momentum.
// It does not use any other external data.
//
// This implementation honours the Strategy interface and thus can be
// registered in the system registry.

// ClassicC041Strategy is the official implementation.
type ClassicC041Strategy struct {
    // history holds the last closing prices.
    history []float64
}

// NewClassicC041Strategy constructs an empty strategy instance.
func NewClassicC041Strategy() *ClassicC041Strategy {
    return &ClassicC041Strategy{history: make([]float64, 0, 2)}
}

// ID returns the strategy id for the registry.
func (s *ClassicC041Strategy) ID() string { return "kra_classic_c041" }

// Version returns a higher‑level version number. The value must be >0.
func (s *ClassicC041Strategy) Version() int { return 1 }

// OnBar applies the strategy to a single completed bar. It produces at most
// one decision: an entry (long or short) when the close change relative
// to the previous bar exceeds 0.5%. Otherwise it produces a wait decision.
func (s *ClassicC041Strategy) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
    decisions := make([]domain.Decision, 0, 1)
    // Append current close.
    if len(s.history) == 2 {
        // keep only the last two closes.
        s.history = s.history[1:]
    }
    s.history = append(s.history, bar.Close)

    if len(s.history) < 2 {
        // Not enough data; wait.
        decisions = append(decisions, domain.Decision{Kind: domain.DecisionWait, Instrument: bar.Instrument})
        return decisions
    }

    prev := s.history[0]
    curr := s.history[1]
    pct := (curr - prev) / prev
    threshold := 0.005 // 0.5% momentum

    if pct >= threshold {
        decisions = append(decisions, domain.Decision{Kind: domain.DecisionEnter, Instrument: bar.Instrument, Side: domain.Long, RiskUSDT: 0})
    } else if pct <= -threshold {
        decisions = append(decisions, domain.Decision{Kind: domain.DecisionEnter, Instrument: bar.Instrument, Side: domain.Short, RiskUSDT: 0})
    } else {
        decisions = append(decisions, domain.Decision{Kind: domain.DecisionWait, Instrument: bar.Instrument})
    }

    return decisions
}

// String provides a human‑readable representation for debugging.
func (s *ClassicC041Strategy) String() string { return fmt.Sprintf("%s v%d", s.ID(), s.Version()) }
