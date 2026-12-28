package strategy

import (
    "testing"

    "emxproj/platform/core/domain"
)

func TestKRAClassicC190Process(t *testing.T) {
    s := NewKRAClassicC190()
    // Two bars: prior bar high 120, low 90; current bar closes at 80.
    bars := []domain.Bar{{Instrument: "X", Close: 100, High: 120, Low: 90}, {Instrument: "X", Close: 80, High: 110, Low: 70}}
    decisions := s.Process(bars, domain.Long)
    if len(decisions) != 1 {
        t.Fatalf("expected one decision, got %d", len(decisions))
    }
    if decisions[0].Kind != domain.DecisionExit {
        t.Fatalf("expected exit decision, got %s", decisions[0].Kind)
    }
    // No exit when trend type mismatches
    decisions = s.Process(bars, domain.Short)
    if len(decisions) != 0 {
        t.Fatalf("expected no decisions for short trend, got %d", len(decisions))
    }
}
