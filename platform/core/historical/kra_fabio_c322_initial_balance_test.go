package historical

import (
	"math"
	"testing"
	"time"
)

func TestKRAFABIOC322SessionBasic(t *testing.T) {
	// Setup timestamps
	start := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	end := start.Add(10 * time.Minute)
	cutoff := start.Add(6 * time.Minute)
	frozen := 2 * time.Minute

	obs := []KRAFABIOC322Observation{
		{Timestamp: start.Add(1 * time.Minute), Price: 100, Volume: 10, AvailableAt: start.Add(1 * time.Minute)},
		{Timestamp: start.Add(3 * time.Minute), Price: 105, Volume: 15, AvailableAt: start.Add(4 * time.Minute)},
		{Timestamp: start.Add(7 * time.Minute), Price: 102, Volume: 8, AvailableAt: start.Add(8 * time.Minute)},
	}

	sess, err := NewKRAFABIOC322Session(start, end, cutoff, frozen, obs)
	if err != nil {
		t.Fatalf("unexpected error: %+v", err)
	}

	// Frozen range
	fStart, fEnd := sess.FrozenRange()
	if !fStart.Equal(start) {
		t.Fatalf("frozen start mismatch %v", fStart)
	}
	if !fEnd.Equal(start.Add(frozen)) {
		t.Fatalf("frozen end mismatch %v", fEnd)
	}

	// Min/Max
	min, max := sess.MinMax()
	if min != 100 || max != 105 {
		t.Fatalf("unexpected min/max: %v/%v", min, max)
	}

	// Coverage
	cov := sess.CoveragePct()
	expectedCov := (2.0 / 3.0) * 100
	if math.Abs(cov-expectedCov) > 1e-6 {
		t.Fatalf("coverage expected %.2f got %.2f", expectedCov, cov)
	}

	if sess.State() != "VALID" {
		t.Fatalf("state expected VALID got %s", sess.State())
	}
}

func TestKRAFABIOC322SessionEmptyObservations(t *testing.T) {
	start := time.Now()
	end := start.Add(1 * time.Hour)
	cutoff := start.Add(30 * time.Minute)
	frozen := 10 * time.Minute

	sess, err := NewKRAFABIOC322Session(start, end, cutoff, frozen, nil)
	if err != nil {
		t.Fatalf("unexpected error: %+v", err)
	}
	min, max := sess.MinMax()
	if !math.IsNaN(min) || !math.IsNaN(max) {
		t.Fatalf("expected NaN min/max, got %v/%v", min, max)
	}
	if sess.CoveragePct() != 0 {
		t.Fatalf("expected 0 coverage for empty obs")
	}
	if sess.State() != "UNKNOWN" {
		t.Fatalf("expected UNKNOWN state, got %s", sess.State())
	}
}

func TestKRAFABIOC322SessionObservationsOutOfRange(t *testing.T) {
	start := time.Now()
	end := start.Add(1 * time.Hour)
	cutoff := start.Add(30 * time.Minute)
	frozen := 10 * time.Minute
	// All observations before start
	obs := []KRAFABIOC322Observation{
		{Timestamp: start.Add(-10 * time.Minute), Price: 50, Volume: 5, AvailableAt: start.Add(-5 * time.Minute)},
	}
	sess, err := NewKRAFABIOC322Session(start, end, cutoff, frozen, obs)
	if err != nil {
		t.Fatalf("unexpected error: %+v", err)
	}
	if sess.State() != "UNKNOWN" {
		t.Fatalf("expected UNKNOWN state, got %s", sess.State())
	}
}
