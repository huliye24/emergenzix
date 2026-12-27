package strategy

import (
	"testing"
	"time"
)

func TestKRAC117C117DetectBreakout(t *testing.T) {
	high := 100.0
	low := 90.0

	// 1. Real continuation: a breakout with no back‑track.
	events1 := []KRAC117C117Event{{Timestamp: time.Now(), Price: 101}, {Timestamp: time.Now(), Price: 102}}
	r1 := KRAC117C117DetectBreakout(events1, high, low)
	if !r1.Breakout || r1.Backtrack {
		t.Errorf("expected breakout without backtrack, got %+v", r1)
	}

	// 2. False breakout: a breakout followed by a back‑track.
	events2 := []KRAC117C117Event{{Timestamp: time.Now(), Price: 101}, {Timestamp: time.Now(), Price: 85}}
	r2 := KRAC117C117DetectBreakout(events2, high, low)
	if !r2.Breakout || !r2.Backtrack {
		t.Errorf("expected breakout with backtrack, got %+v", r2)
	}

	// 3. No breakout: prices stay below the high threshold.
	events3 := []KRAC117C117Event{{Timestamp: time.Now(), Price: 95}, {Timestamp: time.Now(), Price: 95.5}}
	r3 := KRAC117C117DetectBreakout(events3, high, low)
	if r3.Breakout || r3.Backtrack {
		t.Errorf("expected no breakout, got %+v", r3)
	}

	// 4. No trade: empty event list should return zero values.
	events4 := []KRAC117C117Event{}
	r4 := KRAC117C117DetectBreakout(events4, high, low)
	if r4.Breakout || r4.Backtrack {
		t.Errorf("expected zero result for empty events, got %+v", r4)
	}
}
