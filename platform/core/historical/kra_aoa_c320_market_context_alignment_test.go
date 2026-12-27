package historical

import (
	"testing"
	"time"
)

func TestKRAAOAC320AlignMarketContext_basic(t *testing.T) {
	frozen := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	// Build a mix of events
	evs := []KRAAOAC320MarketEvent{
		{Time: frozen.Add(-time.Hour), Feature: 1.5, AvailableAt: frozen.Add(-time.Hour)},               // observed
		{Time: frozen.Add(-2 * time.Hour), Feature: 0, AvailableAt: frozen.Add(-2 * time.Hour)},         // unknown (zero feature)
		{Time: frozen.Add(-30 * time.Minute), Feature: 2.0, AvailableAt: frozen.Add(-30 * time.Minute)}, // observed
		{Time: frozen.Add(1 * time.Hour), Feature: 1.0, AvailableAt: frozen.Add(1 * time.Hour)},         // unobserved, future
	}
	res := KRAAOAC320AlignMarketContext(frozen, nil, evs)

	if res.Observed != 2 {
		t.Fatalf("expected 2 observed, got %d", res.Observed)
	}
	if res.Unknown != 1 {
		t.Fatalf("expected 1 unknown, got %d", res.Unknown)
	}
	if res.Unobserved != 1 {
		t.Fatalf("expected 1 unobserved, got %d", res.Unobserved)
	}
}

func TestKRAAOAC320AlignMarketContext_withDecision(t *testing.T) {
	frozen := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	decision := frozen.Add(-45 * time.Minute)
	evs := []KRAAOAC320MarketEvent{
		{Time: decision, Feature: 3.0, AvailableAt: frozen.Add(-30 * time.Minute)},                     // observed
		{Time: decision.Add(-10 * time.Minute), Feature: 0, AvailableAt: frozen.Add(-5 * time.Minute)}, // unknown
	}
	res := KRAAOAC320AlignMarketContext(frozen, &decision, evs)
	if res.Observed != 1 {
		t.Fatalf("expected 1 observed, got %d", res.Observed)
	}
	if res.Unknown != 1 {
		t.Fatalf("expected 1 unknown, got %d", res.Unknown)
	}
}
