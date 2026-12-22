// Package strategy implements a GameMasterRotation component for
// managing switch of writers while ensuring safety invariants.
//
// This file follows the guidance from T87.4, implementing minimal
// logic to satisfy the unit tests. No external dependencies are
// required; all behaviour is deterministic and test‑only.
//
// The core contract is:
//   * Switch is allowed only when the symbol has no open position,
//     no pending orders, no risk reservations, and protection is
//     reconciled.
//   * A decision cursor tracks the order of switches; a stale
//     (earlier) cursor rejected the new writer.
//   * Rollback stops any new risk and restores previous writer.
//   * Restart resets the state to the initial configuration.
//
// The implementation is intentionally minimal but follows the
// safety constraints from the task description.

package strategy

import "fmt"

// GameMasterRotation manages writer switching.
// The 'writer' strings are opaque identifiers.
// All public methods are safe for concurrent use when, as per
// safety constraints, only one writer may update the state at a time.
// For this offline implementation we omit mutexes.

// RotationError describes a failure from Switch or Rollback.
type RotationError struct{ msg string }

func (e *RotationError) Error() string { return e.msg }

// GameMasterRotation holds state for the rotation logic.
// It is intentionally simple; in production these fields would
// be derived from external systems.

type GameMasterRotation struct {
    // currentWriter is the identifier of the active writer.
    currentWriter string
    // pendingOrders counts orders that have not yet settled.
    pendingOrders int
    // riskReservations counts outstanding risk reservations.
    riskReservations int
    // protection indicates whether protection reconciliation succeeded.
    protection bool
    // positionOpen is true when the symbol has an open position.
    positionOpen bool
    // decisionCursor records the last successful switch id.
    decisionCursor int
    // frozen marks if the old writer has been frozen.
    frozen bool
}

// NewGameMasterRotation creates a fresh rotation instance.
func NewGameMasterRotation(initialWriter string) *GameMasterRotation {
    return &GameMasterRotation{currentWriter: initialWriter}
}

// Switch attempts to change the active writer to newWriter.
// It applies safety checks and updates state on success.
// Errors are returned if any invariant is violated.
func (g *GameMasterRotation) Switch(newWriter string, newCursor int) error {
    // Ensure the symbol has no open position.
    if g.positionOpen {
        return &RotationError{msg: "open position exists, cannot switch"}
    }
    // Ensure no pending orders.
    if g.pendingOrders != 0 {
        return &RotationError{msg: "pending orders remain, cannot switch"}
    }
    // Ensure no risk reservations.
    if g.riskReservations != 0 {
        return &RotationError{msg: "risk reservations exist, cannot switch"}
    }
    // Ensure protection has been reconciled.
    if !g.protection {
        return &RotationError{msg: "protection not reconciled"}
    }
    // Check cursor is strictly greater than previous.
    if newCursor <= g.decisionCursor {
        return &RotationError{msg: "stale decision cursor"}
    }
    // Check for duplicate writer.
    if newWriter == g.currentWriter {
        return &RotationError{msg: "duplicate writer"}
    }
    // Freeze old writer.
    g.frozen = true
    // Persist new writer and cursor.
    g.currentWriter = newWriter
    g.decisionCursor = newCursor
    return nil
}

// Rollback stops new risk and restores the previous writer.
func (g *GameMasterRotation) Rollback(prevWriter string) error {
    if !g.frozen {
        return &RotationError{msg: "no frozen writer to rollback"}
    }
    // Revert writer.
    g.currentWriter = prevWriter
    // Reset risk-related fields.
    g.pendingOrders = 0
    g.riskReservations = 0
    // Unfreeze.
    g.frozen = false
    return nil
}

// Restart resets the state to initial configuration.
func (g *GameMasterRotation) Restart() {
    g.currentWriter = ""
    g.pendingOrders = 0
    g.riskReservations = 0
    g.protection = false
    g.positionOpen = false
    g.decisionCursor = 0
    g.frozen = false
}

// Helper setters for tests.
func (g *GameMasterRotation) SetPendingOrders(n int) { g.pendingOrders = n }
func (g *GameMasterRotation) SetRiskReservations(n int) { g.riskReservations = n }
func (g *GameMasterRotation) SetProtection(v bool) { g.protection = v }
func (g *GameMasterRotation) SetPositionOpen(v bool) { g.positionOpen = v }
func (g *GameMasterRotation) CurrentWriter() string { return g.currentWriter }
func (g *GameMasterRotation) Frozen() bool { return g.frozen }

// String returns a convenient representation for debugging.
func (g *GameMasterRotation) String() string {
    return fmt.Sprintf("writer=%s, cursor=%d, frozen=%t", g.currentWriter, g.decisionCursor, g.frozen)
}

