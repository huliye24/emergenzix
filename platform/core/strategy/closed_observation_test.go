package strategy

import (
	"testing"
	"time"
)

func TestClosedObservationCreation(t *testing.T) {
	layout := "2006-01-02 15:04:05.000"
	bar, _ := time.Parse(layout, "2026-12-22 16:15:00.000")
	decision, _ := time.Parse(layout, "2026-12-22 16:00:31.000")
	receipt, _ := time.Parse(layout, "2026-12-22 16:05:00.000")

	obs, err := NewClosedObservation(bar, decision, receipt, true)
	if err != nil {
		t.Fatalf("unexpected error creating observation: %v", err)
	}
	if !obs.BarEnd.Equal(bar) || !obs.DecisionTime.Equal(decision) || !obs.ReceiptTime.Equal(receipt) || !obs.Complete {
		t.Fatalf("fields not set correctly: %+v", obs)
	}
}

func TestLateDetection(t *testing.T) {
	bar, _ := time.Parse("2006-01-02 15:04:05.000", "2026-12-22 16:15:00.000")
	receiptLate, _ := time.Parse("2006-01-02 15:04:05.000", "2026-12-22 16:20:00.000")
	decision, _ := time.Parse("2006-01-02 15:04:05.000", "2026-12-22 16:00:31.000")

	obs, _ := NewClosedObservation(bar, decision, receiptLate, false)
	if !obs.IsLate() {
		t.Fatalf("expected observation to be late")
	}
}

func TestDuplicateKeyDetection(t *testing.T) {
	m := WrapMap()
	bar, _ := time.Parse("2006-01-02 15:04:05.000", "2026-12-22 16:15:00.000")
	decision, _ := time.Parse("2006-01-02 15:04:05.000", "2026-12-22 16:00:31.000")
	receipt, _ := time.Parse("2006-01-02 15:04:05.000", "2026-12-22 16:05:00.000")

	obs1, _ := NewClosedObservation(bar, decision, receipt, false)
	if err := Insert(m, obs1); err != nil {
		t.Fatalf("unexpected error inserting first obs: %v", err)
	}
	obs2, _ := NewClosedObservation(bar, decision, receipt, false)
	if err := Insert(m, obs2); err != ErrDuplicateKey {
		t.Fatalf("expected duplicate key error, got %v", err)
	}
}

func TestNoBackfillAfterComplete(t *testing.T) {
	bar, _ := time.Parse("2006-01-02 15:04:05.000", "2026-12-22 16:15:00.000")
	decision, _ := time.Parse("2006-01-02 15:04:05.000", "2026-12-22 16:00:31.000")
	receipt, _ := time.Parse("2006-01-02 15:04:05.000", "2026-12-22 16:05:00.000")

	obs, _ := NewClosedObservation(bar, decision, receipt, true)
	newRec, _ := time.Parse("2006-01-02 15:04:05.000", "2026-12-22 16:10:00.000")
	if err := obs.UpdateReceipt(newRec); err != ErrBackfillNotAllowed {
		t.Fatalf("expected backfill error, got %v", err)
	}
}

func TestTailMillisecondsPreserved(t *testing.T) {
	bar, _ := time.Parse("2006-01-02 15:04:05.999", "2026-12-22 16:15:00.999")
	decision, _ := time.Parse("2006-01-02 15:04:05.999", "2026-12-22 16:00:31.999")
	receipt, _ := time.Parse("2006-01-02 15:04:05.999", "2026-12-22 16:05:00.999")

	obs, _ := NewClosedObservation(bar, decision, receipt, false)
	if obs.BarEnd.Nanosecond() != 999000000 {
		t.Fatalf("nanosecond mismatch: %v", obs.BarEnd)
	}
}
