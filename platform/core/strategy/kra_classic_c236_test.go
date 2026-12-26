package strategy

import (
	"testing"
	"time"
)

func TestIsWeekend(t *testing.T) {
	// 2026-12-26T00:00:00Z is a Saturday
	t1, _ := time.Parse(time.RFC3339, "2026-12-26T00:00:00Z")
	if !IsWeekend(t1) {
		t.Fatalf("expected Saturday to be weekend, got false")
	}
	// 2026-12-27T00:00:00Z is a Sunday
	t2, _ := time.Parse(time.RFC3339, "2026-12-27T00:00:00Z")
	if !IsWeekend(t2) {
		t.Fatalf("expected Sunday to be weekend, got false")
	}
	// 2026-12-28T00:00:00Z is a Monday
	t3, _ := time.Parse(time.RFC3339, "2026-12-28T00:00:00Z")
	if IsWeekend(t3) {
		t.Fatalf("expected Monday not to be weekend, got true")
	}
}

func TestTimeBucketUTC(t *testing.T) {
	// Midnight UTC
	t1, _ := time.Parse(time.RFC3339, "2026-12-26T00:00:00Z")
	if got, want := TimeBucketUTC(t1), 0; got != want {
		t.Fatalf("expected bucket 0, got %d", got)
	}
	// 15:45 UTC should be bucket 15
	t2, _ := time.Parse(time.RFC3339, "2026-12-26T15:45:00Z")
	if got, want := TimeBucketUTC(t2), 15; got != want {
		t.Fatalf("expected bucket 15, got %d", got)
	}
	// 23:59:59 UTC should be bucket 23
	t3, _ := time.Parse(time.RFC3339, "2026-12-26T23:59:59Z")
	if got, want := TimeBucketUTC(t3), 23; got != want {
		t.Fatalf("expected bucket 23, got %d", got)
	}
}

func TestWithinTradingWindow(t *testing.T) {
	// 2026-12-26T09:30:00Z should be inside
	t1, _ := time.Parse(time.RFC3339, "2026-12-26T09:30:00Z")
	if !WithinTradingWindow(t1) {
		t.Fatalf("expected 09:30 UTC to be within trading window")
	}
	// 2026-12-26T09:29:59Z outside start
	t2, _ := time.Parse(time.RFC3339, "2026-12-26T09:29:59Z")
	if WithinTradingWindow(t2) {
		t.Fatalf("expected 09:29:59 UTC to be outside trading window")
	}
	// 2026-12-26T16:00:00Z outside end
	t3, _ := time.Parse(time.RFC3339, "2026-12-26T16:00:00Z")
	if WithinTradingWindow(t3) {
		t.Fatalf("expected 16:00 UTC to be outside trading window")
	}
}

func TestExampleMetric(t *testing.T) {
	// Example metric should be 0.5 * 0/24 on Saturday midnight
	t1, _ := time.Parse(time.RFC3339, "2026-12-26T00:00:00Z")
	if got := ExampleMetric(t1); got != 0.0 {
		t.Fatalf("expected 0.0, got %f", got)
	}
	// On Monday 12:00 UTC (hour 12) weight 1
	t2, _ := time.Parse(time.RFC3339, "2026-12-28T12:00:00Z")
	if got := ExampleMetric(t2); got != 0.5 { // 12/24 = 0.5
		t.Fatalf("expected 0.5, got %f", got)
	}
}
