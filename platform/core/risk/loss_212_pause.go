package risk

import (
	"time"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// Loss212C7 adds a universal pause logic that runs before any risk
// evaluation. It makes the system impossible to approve new tranches
// while paused regardless of market data, account balance or
// engine‑level validation.
//
// The component mirrors the interface of other risk adapters and
// delegates to an underlying Engine once the pause flag is cleared.
// The pause flag is intentionally lightweight – no external
// persistence or networking. The pause time and equity captured at
// the moment of pause are available for audit, but are not used
// for any business logic.

type Loss212C7 struct {
	engine       *Engine
	paused       bool
	pauseTime    time.Time
	pausedEquity float64
}

// NewLoss212C7 constructs a new pause adapter backed by an Engine.
func NewLoss212C7(cfg Config) (*Loss212C7, error) {
	eng, err := New(cfg)
	if err != nil {
		return nil, err
	}
	return &Loss212C7{engine: eng}, nil
}

// Pause marks the adapter as paused with the current equity value
// for audit purposes.
func (l *Loss212C7) Pause(equityUSDT float64) {
	l.paused = true
	l.pauseTime = time.Now()
	l.pausedEquity = equityUSDT
}

// Resume clears the pause flag.
func (l *Loss212C7) Resume() {
	l.paused = false
}

// ApproveTranche applies the pause guard before delegating to the
// underlying Engine. If paused, the decision is returned with
// Approved=false and a generic pause reason.
func (l *Loss212C7) ApproveTranche(req Request) domain.RiskDecision {
	if l.paused {
		return domain.RiskDecision{Approved: false, Reason: "risk paused (C7)"}
	}
	return l.engine.ApproveTranche(req)
}

// Config returns the underlying Engine configuration.
func (l *Loss212C7) Config() Config { return l.engine.cfg }

// Paused exposes the current pause state.
func (l *Loss212C7) Paused() bool { return l.paused }
