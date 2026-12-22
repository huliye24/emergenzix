package strategy

import (
	"testing"
	"time"
)

func TestRegisterValidHorizon(t *testing.T) {
	r := NewHorizonRegistry()
	start := time.Now().UTC().Add(-30 * time.Second) // 30 seconds ago
	h := &Horizon{
		Period:     PeriodMin1,
		Symbol:     "BTC",
		Start:      start.Truncate(time.Minute),
		KnownAt:    time.Now().UTC().Add(-61 * time.Second),
		ReceivedAt: time.Now().UTC().Add(-60 * time.Second),
		DecisionAt: time.Now().UTC().Add(-59 * time.Second),
		Data:       DataManifest{Depth: 10, Sequence: 100},
	}
	if err := r.Register(h); err != nil {
		t.Fatalf("unexpected error registering valid horizon: %v", err)
	}
}

func TestRegisterFutureHorizon(t *testing.T) {
	r := NewHorizonRegistry()
	start := time.Now().UTC().Add(5 * time.Minute)
	h := &Horizon{
		Period:     PeriodMin1,
		Symbol:     "BTC",
		Start:      start.Truncate(time.Minute),
		KnownAt:    time.Now().UTC(),
		ReceivedAt: time.Now().UTC(),
		DecisionAt: time.Now().UTC(),
		Data:       DataManifest{Depth: 10, Sequence: 100},
	}
	if err := r.Register(h); err != ErrFuture {
		t.Fatalf("expected ErrFuture, got %v", err)
	}
}

func TestRegisterOverlapSamePeriodSameSymbol(t *testing.T) {
	r := NewHorizonRegistry()
	base := time.Now().UTC().Add(-10 * time.Minute)
	h1 := &Horizon{
		Period:     PeriodMin5,
		Symbol:     "BTC",
		Start:      base.Truncate(5 * time.Minute),
		KnownAt:    time.Now().UTC().Add(-120 * time.Second),
		ReceivedAt: time.Now().UTC().Add(-60 * time.Second),
		DecisionAt: time.Now().UTC().Add(-30 * time.Second),
		Data:       DataManifest{Depth: 10, Sequence: 100},
	}
	if err := r.Register(h1); err != nil {
		t.Fatalf("first register failed: %v", err)
	}
	// Overlap: same period, same symbol, same start with different decision time.
	h2 := &Horizon{
		Period:     PeriodMin5,
		Symbol:     "BTC",
		Start:      base.Truncate(5 * time.Minute), // same start to force overlap
		KnownAt:    time.Now().UTC().Add(-110 * time.Second),
		ReceivedAt: time.Now().UTC().Add(-55 * time.Second),
		DecisionAt: time.Now().UTC().Add(-10 * time.Second), // different decision
		Data:       DataManifest{Depth: 5, Sequence: 200},
	}
	if err := r.Register(h2); err != ErrOverlap {
		t.Fatalf("expected ErrOverlap, got %v", err)
	}
}

func TestRegisterMixedSymbol(t *testing.T) {
	r := NewHorizonRegistry()
	base := time.Now().UTC().Add(-30 * time.Minute)
	h1 := &Horizon{
		Period:     PeriodMin15,
		Symbol:     "BTC",
		Start:      base.Truncate(15 * time.Minute),
		KnownAt:    time.Now().UTC().Add(-900 * time.Second),
		ReceivedAt: time.Now().UTC().Add(-600 * time.Second),
		DecisionAt: time.Now().UTC().Add(-300 * time.Second),
		Data:       DataManifest{Depth: 10, Sequence: 150},
	}
	if err := r.Register(h1); err != nil {
		t.Fatalf("first register failed: %v", err)
	}
	// Same period, same time slot but different symbol.
	h2 := &Horizon{
		Period:     PeriodMin15,
		Symbol:     "ETH",
		Start:      base.Truncate(15 * time.Minute),
		KnownAt:    time.Now().UTC().Add(-890 * time.Second),
		ReceivedAt: time.Now().UTC().Add(-590 * time.Second),
		DecisionAt: time.Now().UTC().Add(-290 * time.Second),
		Data:       DataManifest{Depth: 5, Sequence: 160},
	}
	if err := r.Register(h2); err != ErrMixedSymbol {
		t.Fatalf("expected ErrMixedSymbol, got %v", err)
	}
}

func TestRegisterLateDecision(t *testing.T) {
	r := NewHorizonRegistry()
	base := time.Now().UTC().Add(-45 * time.Minute)
	decisionEarlier := time.Now().UTC().Add(-400 * time.Second)
	h1 := &Horizon{
		Period:     PeriodHour1,
		Symbol:     "BTC",
		Start:      base.Truncate(time.Hour),
		KnownAt:    decisionEarlier.Add(-20 * time.Second),
		ReceivedAt: decisionEarlier.Add(-10 * time.Second),
		DecisionAt: decisionEarlier,
		Data:       DataManifest{Depth: 20, Sequence: 200},
	}
	if err := r.Register(h1); err != nil {
		t.Fatalf("first register failed: %v", err)
	}
	// New horizon for same period with earlier decision time.
	earlierDecision := decisionEarlier.Add(-100 * time.Second)
	h2 := &Horizon{
		Period:     PeriodHour1,
		Symbol:     "BTC",
		Start:      base.Truncate(time.Hour),
		KnownAt:    earlierDecision.Add(-20 * time.Second),
		ReceivedAt: earlierDecision.Add(-10 * time.Second),
		DecisionAt: earlierDecision,
		Data:       DataManifest{Depth: 10, Sequence: 250},
	}
	if err := r.Register(h2); err != ErrLateDecision {
		t.Fatalf("expected ErrLateDecision, got %v", err)
	}
}

func TestTickOrderbookUnavailable(t *testing.T) {
	r := NewHorizonRegistry()
	start := time.Now().UTC().Add(-1 * time.Minute)
	// Orderbook with insufficient depth -> unavailable.
	h := &Horizon{
		Period:     PeriodOrderbook,
		Symbol:     "BTC",
		Start:      start,
		KnownAt:    time.Now().UTC().Add(-70 * time.Second),
		ReceivedAt: time.Now().UTC().Add(-60 * time.Second),
		DecisionAt: time.Now().UTC().Add(-50 * time.Second),
		Data:       DataManifest{Depth: 0, Sequence: 0},
	}
	if err := r.Register(h); err != nil {
		t.Fatalf("registering tick/orderbook failed: %v", err)
	}
	if h.Available() {
		t.Fatalf("expected data to be unavailable, got Available() true")
	}
}
