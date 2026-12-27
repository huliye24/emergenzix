package historical

import (
	"testing"
	"time"
)

// Helper to create a common timestamp.
func kilda17Ts(s string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, s)
	return t
}

func TestKILDA17FullBuyFill(t *testing.T) {
	r, err := NewKILDA17SimulatedFrictionRecord(
		kilda17Ts("2026-12-20T12:00:00Z"),
		kilda17Ts("2026-12-20T11:55:00Z"),
		KILDA17SideBuy,
		"BTC/USD",
		30000.0, // arrival
		30100.0, // reference
		30200.0, // fill
		10.0,    // size
		100.0,   // spread
		1.0,     // slippage
		5.0,     // fee
		"FID123",
		false,
		false,
		"latency1",
		"ID-1111",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.CanonicalID == "" {
		t.Error("CanonicalID expected non‑empty")
	}
	expectedCost := (30200.0-30000.0)*10.0 + 5.0
	if got := r.Cost(); got != expectedCost {
		t.Fatalf("cost mismatch: got %g, want %g", got, expectedCost)
	}
}

func TestKILDA17PartialFill(t *testing.T) {
	r, err := NewKILDA17SimulatedFrictionRecord(
		kilda17Ts("2026-12-20T12:10:00Z"),
		kilda17Ts("2026-12-20T12:05:00Z"),
		KILDA17SideSell,
		"ETH/USD",
		2000.0,
		1995.0,
		1990.0,
		5.0, // partial size
		5.0, // spread
		0.5,
		2.0,
		"FID456",
		true, // partial
		false,
		"latency2",
		"ID-2222",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !r.PartialFill {
		t.Errorf("expected PartialFill true")
	}
}

func TestKILDA17NoFill(t *testing.T) {
	r, err := NewKILDA17SimulatedFrictionRecord(
		kilda17Ts("2026-12-20T12:20:00Z"),
		kilda17Ts("2026-12-20T12:15:00Z"),
		KILDA17SideBuy,
		"LTC/USD",
		150.0,
		149.0,
		0.0, // no fill price
		1.0,
		2.0,
		0.2,
		0.5,
		"FID789",
		false,
		true, // no fill
		"latency3",
		"ID-3333",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !r.NoFill {
		t.Errorf("expected NoFill true")
	}
	if cost := r.Cost(); cost != 0 {
		t.Errorf("expected cost 0 for no fill, got %g", cost)
	}
}

func TestKILDA17MissingReference(t *testing.T) {
	r, err := NewKILDA17SimulatedFrictionRecord(
		kilda17Ts("2026-12-20T12:30:00Z"),
		kilda17Ts("2026-12-20T12:25:00Z"),
		KILDA17SideSell,
		"XRP/USD",
		0.5,
		0.0, // missing reference
		0.6,
		10.0,
		0.01,
		0.001,
		0.0,
		"FID000",
		false,
		false,
		"latency4",
		"ID-4444",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.ReferencePrice != 0 {
		t.Errorf("expected reference price 0, got %g", r.ReferencePrice)
	}
}

func TestKILDA17NegativeSize(t *testing.T) {
	_, err := NewKILDA17SimulatedFrictionRecord(
		kilda17Ts("2026-12-20T12:40:00Z"),
		kilda17Ts("2026-12-20T12:35:00Z"),
		KILDA17SideBuy,
		"ADA/USD",
		1.2,
		1.1,
		1.3,
		-5.0, // invalid size
		0.01,
		0.01,
		0.1,
		"FIDNEG",
		false,
		false,
		"latency5",
		"ID-5555",
	)
	if err == nil {
		t.Fatalf("expected error for negative size")
	}
}
