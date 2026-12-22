package strategy

import (
	"testing"
	"time"
)

// newStatusSampleRecord creates a simple record for testing.
func newStatusSampleRecord(id string, stage Stage) *Record {
	return &Record{
		ID:             id,
		Version:        "v1",
		Symbol:         "TEST",
		EvidenceHashes: map[string]string{string(stage): "hash"},
		Stage:          stage,
		Actor:          "unit_test",
		UTC:            time.Now(),
		Reason:         "test",
	}
}

func TestKSLStatusViewCountsAndActive(t *testing.T) {
	l := NewLedger()
	stages := []Stage{StageCandidate, StageGame, StageHistorical, StagePaper, StageOwnerReview, StageApprovedShadow}
	for i, st := range stages {
		rec := newStatusSampleRecord("cand", st)
		// setting ID with suffix to keep records distinct
		rec.ID = "cand" + string(rune('0'+i))
		if err := l.AddRecord(rec); err != nil {
			t.Fatalf("failed to add record %v: %v", rec.ID, err)
		}
	}

	views := NewKSLStatusView(l, 1.5)

	// Check stage counts
	for _, st := range stages {
		if views.StageCounts[st] != 1 {
			t.Fatalf("expected count 1 for stage %s, got %d", st, views.StageCounts[st])
		}
	}

	// Check active candidate
	if views.ActiveCandidate == nil || views.ActiveCandidate.Stage != StageApprovedShadow {
		t.Fatalf("expected active candidate stage %s, got %+v", StageApprovedShadow, views.ActiveCandidate)
	}

	// EvidenceHashes should contain all stage keys
	if len(views.EvidenceHashes) != len(stages) {
		t.Fatalf("expected %d evidence hashes, got %d", len(stages), len(views.EvidenceHashes))
	}

	// LeaseHeartbeat should be zero
	if !views.LeaseHeartbeat.IsZero() {
		t.Fatalf("expected zero lease heartbeat, got %v", views.LeaseHeartbeat)
	}

	// OwnerQueue empty
	if len(views.OwnerQueue) != 0 {
		t.Fatalf("expected empty owner queue, got %d items", len(views.OwnerQueue))
	}

	// Risk budget matches
	if views.RiskBudget != 1.5 {
		t.Fatalf("expected risk budget 1.5, got %v", views.RiskBudget)
	}

	// Last error empty
	if views.LastError != "" {
		t.Fatalf("expected last error empty, got %q", views.LastError)
	}
}
