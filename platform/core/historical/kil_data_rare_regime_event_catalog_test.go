package historical

import (
	"testing"
	"time"
)

// Helper to kilda18Parse time in UTC RFC3339.
func kilda18Parse(t string) time.Time {
	ts, _ := time.Parse(time.RFC3339, t)
	return ts
}

func TestKILDA18CanonicalIDDeterministic(t *testing.T) {
	start := kilda18Parse("2026-01-01T00:00:00Z")
	end := kilda18Parse("2026-01-02T00:00:00Z")
	meta := map[string]string{"alpha": "1", "beta": "2"}
	e1, err := NewKILDA18Event("", "Liquidity Drought", start, end, "FeedA", meta)
	if err != nil {
		t.Fatalf("failed to create event: %v", err)
	}
	e2, err := NewKILDA18Event("", "Liquidity Drought", start, end, "FeedA", meta)
	if err != nil {
		t.Fatalf("failed to create event: %v", err)
	}
	if e1.ID != e2.ID {
		t.Fatalf("canonical IDs differ: %s vs %s", e1.ID, e2.ID)
	}
}

func TestKILDA18Deduplication(t *testing.T) {
	start1 := kilda18Parse("2026-01-01T00:00:00Z")
	end1 := kilda18Parse("2026-01-10T00:00:00Z")
	meta := map[string]string{"p": "x"}
	e1, _ := NewKILDA18Event("", "Volatility Expansion", start1, end1, "FeedB", meta)
	// Duplicate event (same content)
	e2, _ := NewKILDA18Event("", "Volatility Expansion", start1, end1, "FeedB", meta)

	start2 := kilda18Parse("2026-01-05T00:00:00Z")
	end2 := kilda18Parse("2026-01-15T00:00:00Z")
	e3, _ := NewKILDA18Event("", "Volatility Expansion", start2, end2, "FeedB", meta)

	raw := []KILDA18Event{e1, e2, e3}
	dedup := KILDA18Dedup(raw)
	if len(dedup) != 2 {
		t.Fatalf("expected 2 unique events, got %d", len(dedup))
	}
	// ensure that the duplicate was removed but overlapping is kept
	ids := map[string]struct{}{dedup[0].ID: {}, dedup[1].ID: {}}
	for _, id := range []string{e1.ID, e2.ID, e3.ID} {
		if _, ok := ids[id]; !ok {
			t.Fatalf("unexpected ID %s after dedup: %v", id, ids)
		}
	}
}

func TestKILDA18SortingDeterministic(t *testing.T) {
	a, _ := NewKILDA18Event("", "Liquidity Drought", kilda18Parse("2026-01-10T00:00:00Z"), kilda18Parse("2026-01-11T00:00:00Z"), "FeedX", nil)
	b, _ := NewKILDA18Event("", "Liquidity Drought", kilda18Parse("2026-01-05T00:00:00Z"), kilda18Parse("2026-01-06T00:00:00Z"), "FeedX", nil)
	c, _ := NewKILDA18Event("", "Liquidity Drought", kilda18Parse("2026-01-05T00:00:00Z"), kilda18Parse("2026-01-07T00:00:00Z"), "FeedX", nil)
	unsorted := []KILDA18Event{a, b, c}
	sorted := KILDA18SortCanonical(unsorted)
	if len(sorted) != 3 {
		t.Fatalf("expected 3 events")
	}
	// first should be b, then c, then a
	if !sorted[0].Start.Equal(b.Start) || !sorted[1].Start.Equal(c.Start) || !sorted[2].Start.Equal(a.Start) {
		t.Fatalf("sorting produced wrong order %v", sorted)
	}
}

// End of file
