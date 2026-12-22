package strategy

import (
	"errors"
	"time"
)

// ClosedObservation represents an observation that has been marked as "closed".
// It keeps the decision time, the time the observation was received, the bar
// end time, and whether the observation is complete.
// All times are expected to be in the same location. Millisecond precision
// is preserved.
//
// The struct is deliberately minimal and immutable after creation except for
// the receipt time which can be updated once. Once Complete is set to true
// the observation cannot be backfilled.
//
// This type is used by the strategy package to differentiate 15‑minute
// funding‑flow snapshots from closed candles.
//
// Usage:
//   obs, err := NewClosedObservation(barEnd, decision, receipt, true)
//   if err != nil { ... }
//   if obs.IsLate() { ... }
//   err = obs.Update(newReceipt) // only allowed when !Complete or same value
//
// It intentionally does not depend on any external packages beyond the
// standard library so that it is easy to use in tests.
//
// Notably, Backfill attempts after the observation has been marked complete
// will return an error.
//

type ClosedObservation struct {
	// BarEnd represents the end time of the bar this observation refers to.
	BarEnd time.Time
	// DecisionTime is the time the decision was made.
	DecisionTime time.Time
	// ReceiptTime is the time the observation is received.
	ReceiptTime time.Time
	// Complete indicates whether the observation has been finalized.
	Complete bool
}

// ErrDuplicateKey is returned when an attempt is made to create a
// ClosedObservation with the same BarEnd as an existing observation.
var ErrDuplicateKey = errors.New("duplicate key")

// ErrBackfillNotAllowed is returned when an attempt is made to update a
// Completed observation with a later ReceiptTime.
var ErrBackfillNotAllowed = errors.New("backfill not allowed")

// NewClosedObservation constructs a new ClosedObservation. It validates the
// provided times. BarEnd must not be zero, DecisionTime cannot be after
// BarEnd, and ReceiptTime must be after DecisionTime.
func NewClosedObservation(barEnd, decisionTime, receiptTime time.Time, complete bool) (*ClosedObservation, error) {
	if barEnd.IsZero() {
		return nil, errors.New("barEnd cannot be zero")
	}
	if decisionTime.After(barEnd) {
		return nil, errors.New("decisionTime after barEnd")
	}
	if receiptTime.Before(decisionTime) {
		return nil, errors.New("receiptTime before decisionTime")
	}
	return &ClosedObservation{
		BarEnd:       barEnd,
		DecisionTime: decisionTime,
		ReceiptTime:  receiptTime,
		Complete:     complete,
	}, nil
}

// UpdateReceipt updates the ReceiptTime, if the observation is not complete or if
// the new time is not later than the existing receipt. Returning an error when
// backfilling would occur.
func (c *ClosedObservation) UpdateReceipt(newReceipt time.Time) error {
	if c.Complete && newReceipt.After(c.ReceiptTime) {
		return ErrBackfillNotAllowed
	}
	if newReceipt.Before(c.ReceiptTime) {
		// Backwards update considered invalid for this simple model.
		return ErrBackfillNotAllowed
	}
	c.ReceiptTime = newReceipt
	return nil
}

// IsLate reports whether the receipt happened after the bar end.
func (c *ClosedObservation) IsLate() bool {
	return c.ReceiptTime.After(c.BarEnd)
}

// Key returns a key used for deduplication. Currently just the BarEnd.
func (c *ClosedObservation) Key() time.Time {
	return c.BarEnd
}

// WrapMap provides a simple map that stores ClosedObservation by BarEnd. It
// returns an error if a duplicate key is inserted.
func WrapMap() map[time.Time]*ClosedObservation {
	return make(map[time.Time]*ClosedObservation)
}

func Insert(mapObs map[time.Time]*ClosedObservation, obs *ClosedObservation) error {
	key := obs.Key()
	if _, exists := mapObs[key]; exists {
		return ErrDuplicateKey
	}
	mapObs[key] = obs
	return nil
}
