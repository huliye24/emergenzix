package risk

import (
	"testing"
	"time"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// helper to create a simple request
func newRequest(eq float64, side domain.Side) Request {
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

// Test normal approval path.
func TestLoss212C1_NetworkNormal(t *testing.T) {
	cfg := DefaultConfig()
	l, err := NewLoss212C1(cfg)
	if err != nil {
		t.Fatalf("new engine failed: %v", err)
	}
	req := newRequest(80, domain.Long)
	dec := l.ApproveTranche(req)
	if !dec.Approved {
		t.Fatalf("expected approved, got reason: %s", dec.Reason)
	}
}

// Test pause blocks approvals until resume.
func TestLoss212C1_PauseRejects(t *testing.T) {
	cfg := DefaultConfig()
	l, err := NewLoss212C1(cfg)
	if err != nil {
		t.Fatalf("new engine failed: %v", err)
	}
	// pause regardless of equity
	l.Pause(20)

	req := newRequest(80, domain.Long)
	dec := l.ApproveTranche(req)
	if dec.Approved {
		t.Fatalf("expected reject due to pause, got approved")
	}
	if dec.Reason == "" {
		t.Fatalf("expected reason for pause rejection")
	}
	// resume and approval should succeed
	l.Resume()
	dec = l.ApproveTranche(req)
	if !dec.Approved {
		t.Fatalf("after resume, expected approved; got reason: %s", dec.Reason)
	}
}

// Test that pause persists across equity changes and needs explicit resume.
func TestLoss212C1_PausePersistent(t *testing.T) {
	cfg := DefaultConfig()
	l, err := NewLoss212C1(cfg)
	if err != nil {
		t.Fatalf("new engine failed: %v", err)
	}
	l.Pause(20)
	// high equity, still should be paused
	req := newRequest(80, domain.Long)
	dec := l.ApproveTranche(req)
	if dec.Approved {
		t.Fatalf("expected still paused, got approved")
	}
	// resume explicitly after some time
	time.Sleep(1 * time.Millisecond)
	l.Resume()
	dec = l.ApproveTranche(req)
	if !dec.Approved {
		t.Fatalf("post resume should approve, got: %s", dec.Reason)
	}
}
