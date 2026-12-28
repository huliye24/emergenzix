package strategy

import (
    "testing"
    "github.com/huliye24/emergenzix/platform/core/domain"
)

func TestClassicC041_IDandVersion(t *testing.T) {
    s := NewClassicC041Strategy()
    if got := s.ID(); got != "kra_classic_c041" {
        t.Fatalf("unexpected ID: %s", got)
    }
    if s.Version() != 1 {
        t.Fatalf("unexpected version: %d", s.Version())
    }
}

func TestClassicC041_OnBar_MomentumDecisions(t *testing.T) {
    s := NewClassicC041Strategy()

    // First bar – insufficient history.
    bar1 := domain.Bar{Instrument: "ABC", Close: 100}
    dec1 := s.OnBar(Context{}, bar1)
    if len(dec1) != 1 || dec1[0].Kind != domain.DecisionWait {
        t.Fatalf("expected wait decision on first bar, got %v", dec1)
    }

    // Second bar – 0.6% increase triggers long entry.
    bar2 := domain.Bar{Instrument: "ABC", Close: 100.6}
    dec2 := s.OnBar(Context{}, bar2)
    if len(dec2) != 1 || dec2[0].Kind != domain.DecisionEnter || dec2[0].Side != domain.Long {
        t.Fatalf("expected long entry on second bar, got %v", dec2)
    }

    // Third bar – drops 1.66% from 100.6 to 99, triggers short.
    bar3 := domain.Bar{Instrument: "ABC", Close: 99}
    dec3 := s.OnBar(Context{}, bar3)
    if len(dec3) != 1 || dec3[0].Kind != domain.DecisionEnter || dec3[0].Side != domain.Short {
        t.Fatalf("expected short entry on third bar, got %v", dec3)
    }
}

func TestClassicC041_OnBar_WaitForSmallChange(t *testing.T) {
    s := NewClassicC041Strategy()

    // Establish two bars with small 0.4% rise.
    bar1 := domain.Bar{Instrument: "XYZ", Close: 200}
    s.OnBar(Context{}, bar1)
    bar2 := domain.Bar{Instrument: "XYZ", Close: 200.8} // +0.4%
    dec2 := s.OnBar(Context{}, bar2)
    if len(dec2) != 1 || dec2[0].Kind != domain.DecisionWait {
        t.Fatalf("expected wait decision for 0.4%% rise, got %v", dec2)
    }

    // Then a 0.4% drop should also wait.
    bar3 := domain.Bar{Instrument: "XYZ", Close: 200.4} // -0.2% from previous
    dec3 := s.OnBar(Context{}, bar3)
    if len(dec3) != 1 || dec3[0].Kind != domain.DecisionWait {
        t.Fatalf("expected wait decision for small decrease, got %v", dec3)
    }
}
