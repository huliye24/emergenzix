package strategy_test

import (
    "testing"

    "github.com/huliye24/emergenzix/platform/core/strategy"
    "github.com/huliye24/emergenzix/platform/core/domain"
)

func TestC300StrategyRegistration(t *testing.T) {
    reg := strategy.NewRegistry()
    s := &strategy.C300Strategy{}
    if err := reg.Register(s); err != nil {
        t.Fatalf("register failed: %v", err)
    }
    // Duplicate registration should fail
    if err := reg.Register(s); err == nil {
        t.Fatalf("duplicate registration should fail")
    }
    st, ok := reg.Resolve(s.ID(), s.Version())
    if !ok || st == nil {
        t.Fatalf("resolve failed, got nil or not found")
    }
}

func TestC300StrategyOnBar(t *testing.T) {
    reg := strategy.NewRegistry()
    _ = reg.Register(&strategy.C300Strategy{})

    bar := domain.Bar{Instrument: "BTCUSDT", Open: 50000, Close: 50500}
    decisions := (&strategy.C300Strategy{}).OnBar(strategy.Context{}, bar)
    if len(decisions) != 0 {
        t.Fatalf("expected no decisions, got %d", len(decisions))
    }
}
