package strategy

import (
    "testing"

    "github.com/huliye24/emergenzix/platform/core/domain"
)

func TestHighVolatilityFilter_OnBar(t *testing.T) {
    filter := &HighVolatilityFilter{Threshold: 0.10}

    // Bar with high volatility (15%) should return a Wait decision.
    highVolBar := domain.Bar{Open: 100, High: 115, Low: 90}
    decisions := filter.OnBar(domain.Context{}, highVolBar)
    if len(decisions) != 1 {
        t.Fatalf("expected 1 decision, got %d", len(decisions))
    }
    if decisions[0].Kind != domain.DecisionWait {
        t.Errorf("expected DecisionWait, got %s", decisions[0].Kind)
    }
    if decisions[0].Side != domain.Flat {
        t.Errorf("expected Side Flat for Wait, got %s", decisions[0].Side)
    }

    // Bar with low volatility (5%) should return an Enter decision.
    lowVolBar := domain.Bar{Open: 100, High: 105, Low: 95}
    decisions = filter.OnBar(domain.Context{}, lowVolBar)
    if len(decisions) != 1 {
        t.Fatalf("expected 1 decision, got %d", len(decisions))
    }
    if decisions[0].Kind != domain.DecisionEnter {
        t.Errorf("expected DecisionEnter, got %s", decisions[0].Kind)
    }
    if decisions[0].Side != domain.Long {
        t.Errorf("expected Side Long for Enter, got %s", decisions[0].Side)
    }
}
