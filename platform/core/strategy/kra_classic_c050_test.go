package strategy

import (
	"testing"
	"time"
)

func TestT900x364KRAClassicC050(t *testing.T) {
	window := 5 * time.Second
	detector := T900x364NewKRAClassicC050(window)

	// 1. Jump without reversal
	start := time.Now()
	_, seen := detector.Process(start, true, false)
	if seen {
		t.Fatalf("expected no reversal seen after jump only")
	}

	// 2. Reversal within window
	revWithin := start.Add(2 * time.Second)
	rev, seen := detector.Process(revWithin, false, true)
	if !seen || !rev {
		t.Fatalf("expected reversal detected within window: seen=%v rev=%v", seen, rev)
	}

	// 3. Jump, then reversal after window
	start2 := time.Now()
	detector.Process(start2, true, false)
	revAfter := start2.Add(10 * time.Second)
	rev, seen = detector.Process(revAfter, false, true)
	if !seen || rev {
		t.Fatalf("expected no reversal after window: seen=%v rev=%v", seen, rev)
	}
}

// End of file
