package risk

import (
	"testing"
	"time"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// helper for request
func newLoss212ResidualRequest(eq float64, side domain.Side) Request {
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

func TestResidualNormal(t *testing.T) {
	cfg := DefaultConfig()
	r, err := NewResidual(cfg)
	if err != nil {
		t.Fatalf("failed to create Residual: %v", err)
	}
	dec := r.ApproveTranche(newLoss212ResidualRequest(80, domain.Long))
	if !dec.Approved {
		t.Fatalf("expected approval, got reason: %s", dec.Reason)
	}
}

func TestResidualPauseRejects(t *testing.T) {
	cfg := DefaultConfig()
	r, err := NewResidual(cfg)
	if err != nil {
		t.Fatalf("failed to create Residual: %v", err)
	}
	// pause manually
	r.Pause()

	dec := r.ApproveTranche(newLoss212ResidualRequest(80, domain.Long))
	if dec.Approved {
		t.Fatalf("expected rejection due to pause")
	}
	if dec.Reason == "" {
		t.Fatalf("expected a pause reason")
	}

	// resume and approve
	r.Resume()
	dec = r.ApproveTranche(newLoss212ResidualRequest(80, domain.Long))
	if !dec.Approved {
		t.Fatalf("after resume expected approval: %s", dec.Reason)
	}
}

func TestResidualPersist(t *testing.T) {
	cfg := DefaultConfig()
	r, err := NewResidual(cfg)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	r.Pause()

	// after pause, still blocked
	dec := r.ApproveTranche(newLoss212ResidualRequest(200, domain.Long))
	if dec.Approved {
		t.Fatalf("still paused, should reject")
	}

	// simulate time passing
	time.Sleep(1 * time.Millisecond)
	r.Resume()
	dec = r.ApproveTranche(newLoss212ResidualRequest(200, domain.Long))
	if !dec.Approved {
		t.Fatalf("after resume should allow: %s", dec.Reason)
	}
}
