package risk

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// Loss212C5 implements a residual pause logic separate from risk limits.
// It wraps the base Engine and enforces an explicit pause state.
// Unlike loss_212_latch, it tracks pause over the residual risk flow
// and rejects any new tranche approval while paused.
// The pause state is independent of equity, NEMT, or other evaluation.
// Once paused, the system remains blocked until Resume is called.
// This mirrors the design intent described in T212_KSL_LATCHED_PAUSE.
const Loss212C5 = "Loss212C5"

// Residual holds the base engine and pause flag.
// It is lightweight; no external dependencies.
type Residual struct {
	engine *Engine
	paused bool
}

// NewResidual creates a Residual instance with the given engine.
func NewResidual(cfg Config) (*Residual, error) {
	eng, err := New(cfg)
	if err != nil {
		return nil, err
	}
	return &Residual{engine: eng}, nil
}

// Pause sets the pause flag. It is idempotent.
func (r *Residual) Pause() {
	r.paused = true
}

// Resume clears the pause flag.
func (r *Residual) Resume() {
	r.paused = false
}

// ApproveTranche enforces pause logic before delegating to Engine.
func (r *Residual) ApproveTranche(req Request) domain.RiskDecision {
	if r.paused {
		return domain.RiskDecision{Approved: false, Reason: "risk paused (residual)"}
	}
	return r.engine.ApproveTranche(req)
}

// Config returns the underlying engine config.
func (r *Residual) Config() Config { return r.engine.cfg }

// Paused exposes pause state.
func (r *Residual) Paused() bool { return r.paused }

// Note: To maintain compatibility with existing code, Residual implements
// the same interface signature as other risk components.
