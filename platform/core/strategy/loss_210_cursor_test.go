package strategy

import (
	"testing"
	"time"
)

func TestLoss210Creation(t *testing.T) {
	layout := "2006-01-02 15:04:05.000"
	bar, _ := time.Parse(layout, "2026-12-22 16:15:00.000")
	obs, err := NewLoss210C2(bar, false, false, "", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !obs.BarEnd.Equal(bar) || obs.ObservedClose || obs.TradableClose || obs.Complete {
		t.Fatalf("fields not set correctly: %+v", obs)
	}
}

func TestLoss210DuplicateKeyDetection(t *testing.T) {
	m := WrapLoss210Map()
	bar, _ := time.Parse("2006-01-02 15:04:05.000", "2026-12-22 16:15:00.000")
	obs1, _ := NewLoss210C2(bar, false, false, "", false)
	if err := InsertLoss210C2(m, obs1); err != nil {
		t.Fatalf("unexpected error inserting first: %v", err)
	}
	obs2, _ := NewLoss210C2(bar, false, false, "", false)
	if err := InsertLoss210C2(m, obs2); err != ErrLoss210DuplicateKey {
		t.Fatalf("expected duplicate key error, got %v", err)
	}
}

func TestLoss210NoBackfillAfterComplete(t *testing.T) {
	bar, _ := time.Parse("2006-01-02 15:04:05.000", "2026-12-22 16:15:00.000")
	obs, _ := NewLoss210C2(bar, false, false, "", true)
	if err := obs.UpdateObservedClose(true); err != ErrLoss210BackfillNotAllowed {
		t.Fatalf("expected backfill error, got %v", err)
	}
}

func TestRejectionReason(t *testing.T) {
	bar, _ := time.Parse("2006-01-02 15:04:05.000", "2026-12-22 16:15:00.000")
	obs, _ := NewLoss210C2(bar, false, false, "", false)
	obs.Reject("reason")
	if obs.RejectionReason != "reason" || !obs.Complete {
		t.Fatalf("rejection not recorded correctly: %+v", obs)
	}
}
