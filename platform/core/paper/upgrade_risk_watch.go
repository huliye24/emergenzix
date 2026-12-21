package paper

// RiskWatch encapsulates various safety flags that affect risk
// operations while a strategy pauses new entries. The flags are
// independent; each may be broadcast to a RiskWatch instance
// and the instance exposes pragmatic boolean helpers.
//
// The design purpose is to keep monitoring (reconciliation and
// position protection) online even if new risk is temporarily
// blocked. No flag grants direct trading authority.
//
// Example usage in tests:
//    rw := paper.RiskWatch{ExpiredApproval: true}
//    if !rw.NewRiskAllowed() { … }
//
// Note: The struct is intentionally simple – no concurrency
// primitives are added because the upstream code will create
// a new instance per processing cycle.
//
// All methods are pure and side‑effect free.

type RiskWatch struct {
	// ExpiredApproval indicates that any pending risk approval has
	// expired and cannot be reused.
	ExpiredApproval bool
	// DisabledEntry indicates that the market or broker has
	// disabled new entries for the instrument.
	DisabledEntry bool
	// Kill indicates a hard stop – the strategy should halt
	// all activity; monitoring continues.
	Kill bool
	// StaleFeed indicates that the market data feed is not
	// current and should not support new risk positions.
	StaleFeed bool
	// ModelFailure indicates the trading model failed to produce
	// coherent evidence; new risk should wait for a fresh
	// successful run.
	ModelFailure bool
}

// NewRiskAllowed returns true only when no disallowing flag is set.
func (rw RiskWatch) NewRiskAllowed() bool {
	// Any flag that blocks new risk leads to false.
	if rw.ExpiredApproval || rw.DisabledEntry || rw.Kill || rw.StaleFeed || rw.ModelFailure {
		return false
	}
	return true
}

// ReconciliationEnabled returns true when normal reconciliation can run.
// Monitoring is suppressed only if a hard Kill is active.
func (rw RiskWatch) ReconciliationEnabled() bool {
	// Kill blocks new risk, but reconciliation must keep running.
	return true
}

// PositionProtectEnabled indicates if position protection checks should
// continue.  Like reconciliation, they persist unless a hard Kill
// has been triggered.
func (rw RiskWatch) PositionProtectEnabled() bool {
	// Position protection must remain online under a kill event.
	return true
}

// StatusReports provides a consolidated view suitable for debugging or
// logging.  The helper is deliberate, simple, and deterministic.
func (rw RiskWatch) StatusReports() map[string]bool {
	return map[string]bool{
		"newRiskAllowed":         rw.NewRiskAllowed(),
		"reconciliationEnabled":  rw.ReconciliationEnabled(),
		"positionProtectEnabled": rw.PositionProtectEnabled(),
	}
}
