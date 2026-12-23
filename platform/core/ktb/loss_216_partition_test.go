package ktb

import (
	"testing"
	"time"
)

func TestNewLoss216C2(t *testing.T) {
	// Prepare a list of events spanning two days.
	base := time.Date(2023, 12, 30, 12, 0, 0, 0, time.UTC)
	events := []Event{
		{ID: "e1", Time: base.Add(-24 * time.Hour)}, // Dec 29
		{ID: "e2", Time: base.Add(-12 * time.Hour)}, // Dec 29 18:00
		{ID: "e3", Time: base.Add(24 * time.Hour)},  // Dec 31
	}

	cutoff := base // events on or after 2023-12-30 go to Val
	p := NewLoss216C2(events, cutoff)

	if len(p.Train) != 2 {
		t.Fatalf("expected 2 training events, got %d", len(p.Train))
	}
	if len(p.Val) != 1 {
		t.Fatalf("expected 1 validation event, got %d", len(p.Val))
	}
	if p.Test != nil {
		t.Fatal("test slice should remain nil")
	}
}

// Test that NewLoss216C2 handles an empty input slice without panicking.
func TestNewLoss216C2Empty(t *testing.T) {
	p := NewLoss216C2(nil, time.Now())
	if p == nil {
		t.Fatal("expected non-nil result for empty input")
	}
	if len(p.Train) != 0 || len(p.Val) != 0 || p.Test != nil {
		t.Fatalf("expected all slices empty, got train:%d val:%d test:%v", len(p.Train), len(p.Val), p.Test)
	}
}
