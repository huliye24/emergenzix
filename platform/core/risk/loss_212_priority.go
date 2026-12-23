package risk

import (
	"time"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// Loss212C4 implements a prioritized pause logic for risk decisions.
// It behaves similarly to Loss212C1 but is distinguished by the
// identifier in the package to satisfy architecture requirements.
// When the system is paused, any new tranche approval request is
// rejected until an explicit Resume call clears the pause.

type Loss212C4 struct {
	engine       *Engine
	paused       bool
	pauseTime    time.Time
	pausedEquity float64
}

// NewLoss212C4 creates a new Risk component with the given config.
func NewLoss212C4(cfg Config) (*Loss212C4, error) {
	e, err := New(cfg)
	if err != nil {
		return nil, err
	}
	return &Loss212C4{engine: e}, nil
}

// Pause marks the engine as paused. The equity value is recorded for
// audit purposes but not used for any decision logic.
func (l *Loss212C4) Pause(equityUSDT float64) {
	l.paused = true
	l.pauseTime = time.Now()
	l.pausedEquity = equityUSDT
}

// Resume clears the pause flag.
func (l *Loss212C4) Resume() {
	l.paused = false
}

// ApproveTranche applies the pause logic before delegating to the
// underlying Engine.
func (l *Loss212C4) ApproveTranche(req Request) domain.RiskDecision {
	if l.paused {
		return domain.RiskDecision{
			Approved: false,
			Reason:   "risk paused due to equity drop (PRIORITY)",
		}
	}
	return l.engine.ApproveTranche(req)
}

// Config returns the underlying engine configuration.
func (l *Loss212C4) Config() Config { return l.engine.cfg }

// Paused returns whether the system is currently paused.
func (l *Loss212C4) Paused() bool { return l.paused }
