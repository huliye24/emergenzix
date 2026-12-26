package historical

import (
	"testing"
	"time"
)

func fixedNow() time.Time {
	return time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
}

func TestDuplication(t *testing.T) {
	now := fixedNow()
	embargo := 24 * time.Hour

	w1 := LabelWindow{ID: "win1", Start: now.Add(-1 * time.Hour), End: now, Sealed: false, Validated: false}
	w2 := LabelWindow{ID: "win1", Start: now.Add(1 * time.Hour), End: now.Add(2 * time.Hour), Sealed: false, Validated: false}

	purged, excl := PurgeOverlaps([]LabelWindow{w1, w2}, nil, nil, now, embargo)
	if len(purged) != 1 {
		t.Fatalf("expected 1 purged, got %d", len(purged))
	}
	if len(excl) != 1 {
		t.Fatalf("expected 1 exclusion, got %d", len(excl))
	}
	if excl[0].Reason != "duplicate" {
		t.Fatalf("expected duplicate reason, got %s", excl[0].Reason)
	}
}

func TestMalformed(t *testing.T) {
	now := fixedNow()
	embargo := 24 * time.Hour

	wr := LabelWindow{ID: "bad", Start: now, End: now.Add(-1 * time.Hour), Sealed: false, Validated: false}
	_, excl := PurgeOverlaps([]LabelWindow{wr}, nil, nil, now, embargo)
	if len(excl) != 1 || excl[0].Reason != "malformed" {
		t.Fatalf("expected malformed exclusion, got %v", excl)
	}
}

func TestEmbargo(t *testing.T) {
	now := fixedNow()
	embargo := 24 * time.Hour

	old := LabelWindow{ID: "old", Start: now.Add(-48 * time.Hour), End: now.Add(-47 * time.Hour), Sealed: false, Validated: false}
	_, excl := PurgeOverlaps([]LabelWindow{old}, nil, nil, now, embargo)
	if len(excl) != 1 || excl[0].Reason != "embargo" {
		t.Fatalf("expected embargo exclusion, got %v", excl)
	}
}

func TestValidationOverlap(t *testing.T) {
	now := fixedNow()
	embargo := 24 * time.Hour

	val := LabelWindow{ID: "v1", Start: now.Add(-2 * time.Hour), End: now.Add(-1 * time.Hour), Sealed: false, Validated: true}
	w := LabelWindow{ID: "w1", Start: now.Add(-90 * time.Minute), End: now.Add(30 * time.Minute), Sealed: false, Validated: false}
	_, excl := PurgeOverlaps([]LabelWindow{w}, []LabelWindow{val}, nil, now, embargo)
	if len(excl) != 1 || excl[0].Reason != "validation_overlap" {
		t.Fatalf("expected validation_overlap exclusion, got %v", excl)
	}
}

func TestSealedReuse(t *testing.T) {
	now := fixedNow()
	embargo := 24 * time.Hour

	sealed := LabelWindow{ID: "s1", Start: now.Add(-3 * time.Hour), End: now.Add(-2 * time.Hour), Sealed: true, Validated: false}
	w := LabelWindow{ID: "w1", Start: now.Add(-150 * time.Minute), End: now.Add(-60 * time.Minute), Sealed: true, Validated: false}
	_, excl := PurgeOverlaps([]LabelWindow{w}, nil, []LabelWindow{sealed}, now, embargo)
	if len(excl) != 1 || excl[0].Reason != "sealed_reuse" {
		t.Fatalf("expected sealed_reuse exclusion, got %v", excl)
	}
}

func TestHalfOpenBoundary(t *testing.T) {
	now := fixedNow()
	embargo := 24 * time.Hour

	val := LabelWindow{ID: "v1", Start: now.Add(-2 * time.Hour), End: now.Add(-1 * time.Hour), Sealed: false, Validated: true}
	w := LabelWindow{ID: "w1", Start: now.Add(-1 * time.Hour), End: now.Add(1 * time.Hour), Sealed: false, Validated: false}
	_, excl := PurgeOverlaps([]LabelWindow{w}, []LabelWindow{val}, nil, now, embargo)
	if len(excl) != 0 {
		t.Fatalf("expected no exclusion for half-open boundary, got %v", excl)
	}
}

func TestProperWindow(t *testing.T) {
	now := fixedNow()
	embargo := 24 * time.Hour

	w := LabelWindow{ID: "good", Start: now.Add(-1 * time.Hour), End: now.Add(1 * time.Hour), Sealed: false, Validated: false}
	purged, excl := PurgeOverlaps([]LabelWindow{w}, nil, nil, now, embargo)
	if len(purged) != 1 || len(excl) != 0 {
		t.Fatalf("expected 1 purged, 0 excl, got %d purged %d excl", len(purged), len(excl))
	}
}

func TestHashDeterministic(t *testing.T) {
	now := fixedNow()
	w := LabelWindow{ID: "hash", Start: now.Add(-1 * time.Hour), End: now, Sealed: false, Validated: false}
	_, excl := PurgeOverlaps([]LabelWindow{w}, nil, nil, now, 0)
	if len(excl) == 0 {
		t.Fatalf("expected exclusion for embargo=0 to trigger embargo exclusion")
	}
	expectedHash := hashWindow(w)
	if excl[0].Hash != expectedHash {
		t.Fatalf("hash mismatch: %s vs %s", excl[0].Hash, expectedHash)
	}
}
