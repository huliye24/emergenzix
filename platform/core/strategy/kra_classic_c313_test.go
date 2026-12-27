package strategy

import (
	"testing"
	"time"
)

func TestKRAC313Confirm(t *testing.T) {
	// Event time is within decision grid
	t0 := time.Date(2026, time.December, 27, 10, 0, 0, 0, time.UTC)
	inp := KRAC313Input{
		Asset:        "BTCUSD",
		DecisionGrid: []time.Time{t0, t0.Add(time.Hour)},
		EventTime:    t0,
		Simulated:    true,
		Spread:       0.1,
	}
	k := NewKRAC313()
	final, audit := k.Run(inp)
	if final != KRAC313StateReview {
		t.Fatalf("expected final state REVIEW, got %s", final)
	}
	if !krac313Contains(audit, "State: CONFIRMED_SIM") {
		t.Fatalf("audit missing CONFIRMED_SIM: %v", audit)
	}
}

func TestKRAC313Reject(t *testing.T) {
	t0 := time.Date(2026, time.December, 27, 11, 0, 0, 0, time.UTC)
	inp := KRAC313Input{
		Asset:        "BTCUSD",
		DecisionGrid: []time.Time{t0, t0.Add(time.Hour)},
		EventTime:    t0,
		Simulated:    false,
		Spread:       0.1,
	}
	k := NewKRAC313()
	final, audit := k.Run(inp)
	if final != KRAC313StateReview {
		t.Fatalf("expected final state REVIEW, got %s", final)
	}
	if !krac313Contains(audit, "State: REJECT") {
		t.Fatalf("audit missing REJECT: %v", audit)
	}
}

func krac313Contains(slice []string, val string) bool {
	for _, s := range slice {
		if s == val {
			return true
		}
	}
	return false
}
