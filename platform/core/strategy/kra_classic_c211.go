package strategy

import (
    "github.com/huliye24/emergenzix/platform/core/domain"
)

// HighVolatilityFilter implements a simple high‑volatility event screen.
// It produces a Decision to Wait when the bar’s volatility exceeds
// Threshold, otherwise it suggests an Enter decision.
// The implementation follows Strategy interface semantics.

type HighVolatilityFilter struct {
    Threshold float64 // % change threshold (e.g., 0.10 for 10%)
}

func (h *HighVolatilityFilter) ID() string   { return "kra-classic-c211" }
func (h *HighVolatilityFilter) Version() int { return 1 }

// OnBar analyzes a completed market bar and returns a single decision.
// Volatility is approximated as (High – Low) / Open.
func (h *HighVolatilityFilter) OnBar(ctx domain.Context, bar domain.Bar) []domain.Decision {
    // Guard against division by zero.
    if bar.Open == 0 {
        return []domain.Decision{{Kind: domain.DecisionWait, Side: domain.Flat, Reason: "open zero"}}
    }
    vol := (bar.High - bar.Low) / bar.Open
    if vol > h.Threshold {
        return []domain.Decision{{Kind: domain.DecisionWait, Side: domain.Flat, Reason: "high volatility"}}
    }
    return []domain.Decision{{Kind: domain.DecisionEnter, Side: domain.Long, RiskUSDT: 0, Reason: "low volatility"}}
}
