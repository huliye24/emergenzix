package historical

import (
	"testing"
	"time"
)

// helper for test time stamps based on epoch seconds
func kilda04Ts(sec int64) time.Time {
	return time.Unix(sec, 0).UTC()
}

func TestKILDA04RevisionCensusValidChain(t *testing.T) {
	// Construct a simple valid series of revisions
	eventStart := kilda04Ts(1000)
	eventEnd := kilda04Ts(2000)

	rev1 := kilda04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, kilda04Ts(1100), kilda04Ts(1200), "id1", "", "initial")
	rev2 := kilda04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, kilda04Ts(1300), kilda04Ts(1400), "id2", "id1", "correction")
	rev3 := kilda04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, kilda04Ts(1500), kilda04Ts(1600), "id3", "id2", "correction")

	census, err := NewKILDA04RevisionCensus([]KILDA04Revision{rev1, rev2, rev3})
	if err != nil {
		t.Fatalf("unexpected error building census: %v", err)
	}

	// Test eligibility at various cutoffs
	if _, err := census.EligibleVersionProof(kilda04Ts(1150)); err == nil {
		t.Error("expected no revision before available time of first record")
	}

	res, err := census.EligibleVersionProof(kilda04Ts(1250))
	if err != nil || res.ContentID != "id1" {
		t.Fatalf("expected id1 for cutoff 1250, got %v, err %v", res, err)
	}

	res, err = census.EligibleVersionProof(kilda04Ts(1450))
	if err != nil || res.ContentID != "id2" {
		t.Fatalf("expected id2 for cutoff 1450, got %v, err %v", res, err)
	}

	res, err = census.EligibleVersionProof(kilda04Ts(1700))
	if err != nil || res.ContentID != "id3" {
		t.Fatalf("expected id3 for cutoff 1700, got %v, err %v", res, err)
	}
}

func TestKILDA04RevisionCensusDuplicateContentID(t *testing.T) {
	eventStart, eventEnd := kilda04Ts(1000), kilda04Ts(2000)
	rev1 := kilda04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, kilda04Ts(1100), kilda04Ts(1200), "dup", "", "init")
	rev2 := kilda04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, kilda04Ts(1300), kilda04Ts(1400), "dup", "dup", "corr")
	_, err := NewKILDA04RevisionCensus([]KILDA04Revision{rev1, rev2})
	if err == nil {
		t.Error("expected error for duplicate content ID")
	}
}

func TestKILDA04RevisionCensusOutOfOrderObserved(t *testing.T) {
	eventStart, eventEnd := kilda04Ts(1000), kilda04Ts(2000)
	rev1 := kilda04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, kilda04Ts(1300), kilda04Ts(1400), "id1", "", "init")
	rev2 := kilda04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, kilda04Ts(1100), kilda04Ts(1200), "id2", "id1", "corr")
	_, err := NewKILDA04RevisionCensus([]KILDA04Revision{rev1, rev2})
	if err == nil {
		t.Error("expected error for out of order observed time")
	}
}

func TestKILDA04RevisionCensusMissingPredecessor(t *testing.T) {
	eventStart, eventEnd := kilda04Ts(1000), kilda04Ts(2000)
	rev1 := kilda04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, kilda04Ts(1100), kilda04Ts(1200), "id1", "", "init")
	rev2 := kilda04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, kilda04Ts(1300), kilda04Ts(1400), "id2", "nonexist", "corr")
	_, err := NewKILDA04RevisionCensus([]KILDA04Revision{rev1, rev2})
	if err == nil {
		t.Error("expected error for missing predecessor")
	}
}

func TestKILDA04RevisionCensusSameAvailableTimestamp(t *testing.T) {
	eventStart, eventEnd := kilda04Ts(1000), kilda04Ts(2000)
	rev1 := kilda04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, kilda04Ts(1100), kilda04Ts(1200), "id1", "", "init")
	rev2 := kilda04NewRevision("ex", "BTCUSD", "price", eventStart, eventEnd, kilda04Ts(1300), kilda04Ts(1200), "id2", "id1", "corr")
	_, err := NewKILDA04RevisionCensus([]KILDA04Revision{rev1, rev2})
	if err != nil {
		// creation passes because available timestamps are equal; the conflict is detected on query
		return
	}
	census, _ := NewKILDA04RevisionCensus([]KILDA04Revision{rev1, rev2})
	_, err = census.EligibleVersionProof(kilda04Ts(1300))
	if err == nil {
		t.Error("expected conflict error due to same available timestamp")
	}
}
