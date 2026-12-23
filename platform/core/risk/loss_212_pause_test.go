package risk

import (
	"testing"
	"time"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// helper to create a basic request
func newLoss212PauseRequest(eq float64, side domain.Side) Request {
	return Request{
		Instrument: "BTCUSDT",
		Side:       side,
		Entry:      30000,
		Stop:       29000,
		RiskUSDT:   5,
		EquityUSDT: eq,
		Existing:   []domain.Tranche{},
	}
}

// Test normal approval path when not paused.
func TestLoss212C7_NormalApproval(t *testing.T) {
	cfg := DefaultConfig()
	l, err := NewLoss212C7(cfg)
	if err != nil {
		t.Fatalf("new engine failed: %v", err)
	}
	dec := l.ApproveTranche(newLoss212PauseRequest(80, domain.Long))
	if !dec.Approved {
		t.Fatalf("expected approved, got reason: %s", dec.Reason)
	}
}

// Test that paused state blocks approvals until resumed.
func TestLoss212C7_PauseRejects(t *testing.T) {
	cfg := DefaultConfig()
	l, err := NewLoss212C7(cfg)
	if err != nil {
		t.Fatalf("new engine failed: %v", err)
	}
	l.Pause(20)

	dec := l.ApproveTranche(newLoss212PauseRequest(80, domain.Long))
	if dec.Approved {
		t.Fatalf("expected reject due to pause, got approved")
	}
	if dec.Reason == "" {
		t.Fatalf("expected pause reason, got empty")
	}
	// resume and check approval again
	l.Resume()
	dec = l.ApproveTranche(newLoss212PauseRequest(80, domain.Long))
	if !dec.Approved {
		t.Fatalf("after resume expected approved, got reason: %s", dec.Reason)
	}
}

// Test pause persistence and resumption after a delay.
func TestLoss212C7_PausePersistent(t *testing.T) {
	cfg := DefaultConfig()
	l, err := NewLoss212C7(cfg)
	if err != nil {
		t.Fatalf("new engine failed: %v", err)
	}
	l.Pause(20)
	dec := l.ApproveTranche(newLoss212PauseRequest(80, domain.Long))
	if dec.Approved {
		t.Fatalf("still paused, should reject")
	}
	time.Sleep(1 * time.Millisecond)
	l.Resume()
	dec = l.ApproveTranche(newLoss212PauseRequest(80, domain.Long))
	if !dec.Approved {
		t.Fatalf("post resume should approve, got: %s", dec.Reason)
	}
}

// Test that pause overrides any engine validation failure.
func TestLoss212C7_PauseOverridesFailures(t *testing.T) {
	cfg := DefaultConfig()
	l, err := NewLoss212C7(cfg)
	if err != nil {
		t.Fatalf("new engine failed: %v", err)
	}
	l.Pause(20)

	// invalid side (Flat) should normally be rejected by engine, but pause
	// should dominate.
	dec := l.ApproveTranche(newLoss212PauseRequest(80, domain.Flat))
	if dec.Approved {
		t.Fatalf("pause should reject even on engine failure")
	}
	if dec.Reason != "risk paused (C7)" {
		t.Fatalf("expected pause reason, got: %s", dec.Reason)
	}

	// invalid stop price (zero) should also be overridden by pause
	dec = l.ApproveTranche(Request{Instrument: "BTCUSDT", Side: domain.Long, Entry: 30000, Stop: 0, RiskUSDT: 5, EquityUSDT: 80, Existing: []domain.Tranche{}})
	if dec.Approved {
		t.Fatalf("pause should reject invalid stop")
	}
	if dec.Reason != "risk paused (C7)" {
		t.Fatalf("expected pause reason, got: %s", dec.Reason)
	}
}
