package strategy

import (
	"testing"
	"time"
)

func TestKILBoundedCollection_CollectEvidence(t *testing.T) {
	now := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)
	deadline := now.Add(24 * time.Hour)
	coll := NewKILBoundedCollection(10, 1*time.Hour, deadline)

	reasons := []Reason{
		{ID: "1", Excluded: false, Category: "catA", Window: 5 * time.Hour},
		{ID: "2", Excluded: false, Category: "catB", Window: 3 * time.Hour},
		{ID: "3", Excluded: true, Category: "catC", Window: 2 * time.Hour},
		{ID: "4", Excluded: false, Category: "catA", Window: 1 * time.Hour}, // duplicate
	}

	reqs, err := coll.CollectEvidence(now, reasons)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(reqs) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(reqs))
	}
	// verify expiry
	for _, r := range reqs {
		if r.Category == "catA" && !r.Expiry.Equal(now.Add(5*time.Hour)) {
			t.Error("catA expiry incorrect")
		}
		if r.Category == "catB" && !r.Expiry.Equal(now.Add(3*time.Hour)) {
			t.Error("catB expiry incorrect")
		}
	}

	// duplicate request should be skipped
	reqs2, err := coll.CollectEvidence(now.Add(30*time.Minute), reasons)
	if err != nil {
		t.Fatalf("unexpected error second call: %v", err)
	}
	if len(reqs2) != 0 {
		t.Fatalf("expected 0 new requests due to duplicate category hit cooldown, got %d", len(reqs2))
	}

	// budget exhaustion
	collFull := NewKILBoundedCollection(1, 0, deadline)
	_, err = collFull.CollectEvidence(now, []Reason{{ID: "1", Excluded: false, Category: "cat", Window: 1 * time.Hour}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_, err = collFull.CollectEvidence(now, []Reason{{ID: "2", Excluded: false, Category: "cat2", Window: 1 * time.Hour}})
	if err == nil {
		t.Fatalf("expected error due to budget exhausted, got nil")
	}

	// deadline passed
	collDeadline := NewKILBoundedCollection(5, 0, now) // deadline is now
	_, err = collDeadline.CollectEvidence(now.Add(1*time.Hour), []Reason{{ID: "1", Excluded: false, Category: "cat", Window: 1 * time.Hour}})
	if err == nil {
		t.Fatalf("expected deadline error, got nil")
	}
}
