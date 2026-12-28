package strategy

import (
	"testing"
	"time"
)

func TestKILFE12KILFEStatus_NoisyWindow(t *testing.T) {
	// baseline 100, noisy spike 150, then 110 => should still be candidate
	win1 := KILFE12KILFEWindow{Factor: "A", Value: 100, Time: time.Now()}
	win2 := KILFE12KILFEWindow{Factor: "A", Value: 150, Time: time.Now().Add(1 * time.Hour)}
	win3 := KILFE12KILFEWindow{Factor: "A", Value: 110, Time: time.Now().Add(2 * time.Hour)}
	status, err := KILFE12KILFECategorize([]KILFE12KILFEWindow{win1, win2, win3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != KILFE12KILFECandidate {
		t.Fatalf("expected %q, got %q", KILFE12KILFECandidate, status)
	}
}

func TestKILFE12KILFEStatus_SustainedDecay(t *testing.T) {
	win1 := KILFE12KILFEWindow{Factor: "B", Value: 100, Time: time.Now()}
	win2 := KILFE12KILFEWindow{Factor: "B", Value: 90, Time: time.Now().Add(1 * time.Hour)}
	win3 := KILFE12KILFEWindow{Factor: "B", Value: 80, Time: time.Now().Add(2 * time.Hour)}
	status, err := KILFE12KILFECategorize([]KILFE12KILFEWindow{win1, win2, win3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != KILFE12KILFEDegraded {
		t.Fatalf("expected %q, got %q", KILFE12KILFEDegraded, status)
	}
}

func TestKILFE12KILFEStatus_DuplicateWindowError(t *testing.T) {
	now := time.Now()
	win1 := KILFE12KILFEWindow{Factor: "C", Value: 100, Time: now}
	win2 := KILFE12KILFEWindow{Factor: "C", Value: 110, Time: now} // duplicate time
	_, err := KILFE12KILFECategorize([]KILFE12KILFEWindow{win1, win2})
	if err == nil {
		t.Fatalf("expected error for duplicate timestamps")
	}
}

func TestKILFE12KILFEStatus_NegativeResult(t *testing.T) {
	win1 := KILFE12KILFEWindow{Factor: "D", Value: 100, Time: time.Now()}
	win2 := KILFE12KILFEWindow{Factor: "D", Value: -5, Time: time.Now().Add(1 * time.Hour)}
	status, err := KILFE12KILFECategorize([]KILFE12KILFEWindow{win1, win2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != KILFE12KILFEREtiredRecommended {
		t.Fatalf("expected %q, got %q", KILFE12KILFEREtiredRecommended, status)
	}
}

func TestKILFE12KILFEStatus_ThresholdEquality(t *testing.T) {
	// baseline 100, last exactly 105 => candidate (threshold equality)
	win1 := KILFE12KILFEWindow{Factor: "E", Value: 100, Time: time.Now()}
	win2 := KILFE12KILFEWindow{Factor: "E", Value: 105, Time: time.Now().Add(1 * time.Hour)}
	status, err := KILFE12KILFECategorize([]KILFE12KILFEWindow{win1, win2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status != KILFE12KILFECandidate {
		t.Fatalf("expected %q, got %q", KILFE12KILFECandidate, status)
	}
}

func TestKILFE12KILFEStatus_StaleMissingCohortDrift(t *testing.T) {
	// Missing a window in the sequence but still uses first and last
	win1 := KILFE12KILFEWindow{Factor: "F", Value: 100, Time: time.Now()}
	// skip 1 hour
	win3 := KILFE12KILFEWindow{Factor: "F", Value: 80, Time: time.Now().Add(2 * time.Hour)}
	status, err := KILFE12KILFECategorize([]KILFE12KILFEWindow{win1, win3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 20% drop -> degraded
	if status != KILFE12KILFEDegraded {
		t.Fatalf("expected %q, got %q", KILFE12KILFEDegraded, status)
	}
}
