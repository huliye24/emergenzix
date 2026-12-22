package strategy

import (
	"testing"
	"time"
)

func newSampleRecord(id string, stage Stage) *Record {
	return &Record{
		ID:             id,
		Version:        "v1",
		Symbol:         "TEST",
		EvidenceHashes: map[string]string{"hash": "abc"},
		Stage:          stage,
		Actor:          "unit_test",
		UTC:            time.Now(),
		Reason:         "test",
	}
}

func TestLedgerDuplicate(t *testing.T) {
	l := NewLedger()
	rec := newSampleRecord("cand1", StageCandidate)
	if err := l.AddRecord(rec); err != nil {
		t.Fatalf("unexpected error adding record: %v", err)
	}
	if err := l.AddRecord(rec); err != errDuplicateID {
		t.Fatalf("expected duplicate error, got %v", err)
	}
}

func TestLedgerMissingEvidence(t *testing.T) {
	l := NewLedger()
	rec := newSampleRecord("cand2", StageCandidate)
	rec.EvidenceHashes = nil
	if err := l.AddRecord(rec); err != errMissingEvidence {
		t.Fatalf("expected missing evidence error, got %v", err)
	}
}

func TestLedgerIllegalTransition(t *testing.T) {
	l := NewLedger()
	rec := newSampleRecord("cand3", StageCandidate)
	if err := l.AddRecord(rec); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Attempt to insert lower stage again
	lowerRec := newSampleRecord("cand3", StageCandidate)
	lowerRec.Stage = StageCandidate
	if err := l.AddRecord(lowerRec); err != errIllegalTransition {
		t.Fatalf("expected illegal transition error, got %v", err)
	}
}

func TestLedgerLiveEligibility(t *testing.T) {
	l := NewLedger()
	// Shadow first
	shadowRec := newSampleRecord("cand4", StageApprovedShadow)
	if err := l.AddRecord(shadowRec); err != nil {
		t.Fatalf("unexpected error adding shadow: %v", err)
	}
	// Live after shadow
	liveRec := newSampleRecord("cand4", StageApprovedLive)
	if err := l.AddRecord(liveRec); err != nil {
		t.Fatalf("unexpected error adding live: %v", err)
	}
	if !liveRec.LiveEligible {
		t.Fatalf("expected live eligible true")
	}

	// Attempt live before shadow
	l2 := NewLedger()
	err := l2.AddRecord(newSampleRecord("cand5", StageApprovedLive))
	if err != errLiveUnavailable {
		t.Fatalf("expected live unavailable error, got %v", err)
	}
}
