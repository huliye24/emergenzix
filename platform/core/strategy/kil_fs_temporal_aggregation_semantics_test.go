package strategy

import (
	"testing"
	"time"
)

func TestKILFS02_SumFlow(t *testing.T) {
	a := NewKILFS02Aggregator()
	vals := []float64{1.0, 2.0, 3.0}
	times := []time.Time{time.Now(), time.Now().Add(time.Minute), time.Now().Add(2 * time.Minute)}
	res, err := a.SumFlow(vals, times, time.Minute, UnitMinutes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 1 || res[0] != 6.0 {
		t.Fatalf("expected sum 6.0, got %v", res)
	}
}

func TestKILFS02_SnapshotLast(t *testing.T) {
	a := NewKILFS02Aggregator()
	vals := []float64{10.0, 20.0, 30.0}
	times := []time.Time{time.Now(), time.Now().Add(time.Minute), time.Now().Add(2 * time.Minute)}
	last, err := a.SnapshotLast(vals, times, 0, UnitHours)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if last != 30.0 {
		t.Fatalf("expected last value 30.0, got %v", last)
	}
}

func TestKILFS02_CounterDelta_ResetPolicy(t *testing.T) {
	a := NewKILFS02Aggregator()
	prev := []int{0, 10}
	curr := []int{5, 8}
	delta, err := a.CounterDelta(prev, curr, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// With reset policy, negative differences are treated as a reset: use current value.
	if delta[0] != 5 || delta[1] != 8 {
		t.Fatalf("expected deltas [5,8], got %v", delta)
	}
}

func TestKILFS02_EventDedup(t *testing.T) {
	a := NewKILFS02Aggregator()
	seen := make(map[string]struct{})
	if !a.EventDedup(seen, "ev1") {
		t.Fatalf("should accept first event")
	}
	if a.EventDedup(seen, "ev1") {
		t.Fatalf("should reject duplicate event")
	}
}

func TestKILFS02_FundingAccrual(t *testing.T) {
	a := NewKILFS02Aggregator()
	samples := []float64{0.5, 1.0, 1.5}
	sum, err := a.FundingAccrual(samples, time.Hour, UnitHours)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sum != 3.0 {
		t.Fatalf("expected sum 3.0, got %v", sum)
	}
}

func TestKILFS02_SumOI_Rejection(t *testing.T) {
	a := NewKILFS02Aggregator()
	_, err := a.SumOI([]float64{1, 2}, []time.Time{time.Now(), time.Now()})
	if err == nil {
		t.Fatalf("expected error for OI summation")
	}
}
