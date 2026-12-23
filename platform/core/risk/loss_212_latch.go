package risk

import (
	"time"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// Loss212C1 implements the new LATCH logic for risk pausing.
// It wraps the existing Engine and propagates all approval logic
// while maintaining a persistent pause state.
// The pause is independent of existing risk limits.
// Once pause is triggered, any new tranche approval is denied
// until a resume authorization clears the pause.
// The pause time and equity at the time of pause are recorded
// for reference but are not used beyond state information.
// The behaviour mirrors the original Engine for all other
// risk decisions.
// NOTE: The component is intentionally lightweight and holds no
// external dependencies beyond the Engine.

type Loss212C1 struct {
	engine       *Engine
	paused       bool
	pauseTime    time.Time
	pausedEquity float64
}

// NewLoss212C1 creates a new component with the given configuration.
func NewLoss212C1(cfg Config) (*Loss212C1, error) {
	e, err := New(cfg)
	if err != nil {
		return nil, err
	}
	return &Loss212C1{engine: e}, nil
}

// Pause triggers a manual pause. In production, this would be called
// when equity drops below the threshold defined by the risk config.
func (l *Loss212C1) Pause(equityUSDT float64) {
	l.paused = true
	l.pauseTime = time.Now()
	l.pausedEquity = equityUSDT
}

// Resume clears a pause. Without an explicit resume, the system
// will remain in a paused state and all new tranches will be rejected.
func (l *Loss212C1) Resume() {
	l.paused = false
}

// ApproveTranche applies the pause logic before delegating to
// the underlying Engine.
func (l *Loss212C1) ApproveTranche(req Request) domain.RiskDecision {
	if l.paused {
		return domain.RiskDecision{
			Approved: false,
			Reason:   "risk paused due to equity drop (LATCH)",
		}
	}
	return l.engine.ApproveTranche(req)
}

// Config returns the underlying engine configuration.
func (l *Loss212C1) Config() Config { return l.engine.cfg }

// Paused returns whether the system is currently paused.
func (l *Loss212C1) Paused() bool { return l.paused }
