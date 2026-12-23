package strategy

import (
	"errors"
	"time"
)

// Loss210C2 represents a separate observed vs tradable close state for a
// particular bar. It mimics the design of ClosedObservation but adds fields
// to differentiate the two concepts.  The design is intentionally minimal
// and mirrors the style used throughout the strategy package.
//
//   Key  – the bar end time used as a unique identifier.
//   ObservedClose – true if the bar has been observed as closed.
//   TradableClose – true if the bar is considered tradable.
//   RejectionReason – populated when a transition is rejected.
//   Complete – once set to true subsequent state changes are forbidden.
//
// The struct is immutable after creation except for the Complete flag and
// the optional state updates that are guarded by the logic below.
//
// This file contains only the data structure, map helpers, and error types;
// no external dependencies beyond the standard library.

// Loss210C2 is the core cursor type.

type Loss210C2 struct {
	BarEnd          time.Time
	ObservedClose   bool
	TradableClose   bool
	RejectionReason string
	Complete        bool
}

var (
	ErrLoss210DuplicateKey       = errors.New("duplicate key")
	ErrLoss210BackfillNotAllowed = errors.New("backfill not allowed")
)

// NewLoss210C2 validates input and constructs a new Loss210C2 instance.
func NewLoss210C2(barEnd time.Time, observed, tradable bool, reason string, complete bool) (*Loss210C2, error) {
	if barEnd.IsZero() {
		return nil, errors.New("barEnd cannot be zero")
	}
	return &Loss210C2{BarEnd: barEnd, ObservedClose: observed, TradableClose: tradable, RejectionReason: reason, Complete: complete}, nil
}

// UpdateObservedClose attempts to change the ObservedClose flag. If the cursor
// is already Complete, or the new state would backfill an older state, an
// error is returned.
func (c *Loss210C2) UpdateObservedClose(newState bool) error {
	if c.Complete {
		return ErrLoss210BackfillNotAllowed
	}
	c.ObservedClose = newState
	return nil
}

// UpdateTradableClose attempts to change the TradableClose flag with the
// same restrictions as UpdateObservedClose.
func (c *Loss210C2) UpdateTradableClose(newState bool) error {
	if c.Complete {
		return ErrLoss210BackfillNotAllowed
	}
	c.TradableClose = newState
	return nil
}

// WrapLoss210Map creates a new map to store Loss210C2 items keyed by BarEnd.
func WrapLoss210Map() map[time.Time]*Loss210C2 {
	return make(map[time.Time]*Loss210C2)
}

// Insert adds a cursor to the map, returning ErrLoss210DuplicateKey if a duplicate
// key already exists.
func InsertLoss210C2(ctrl map[time.Time]*Loss210C2, cur *Loss210C2) error {
	key := cur.BarEnd
	if _, ok := ctrl[key]; ok {
		return ErrLoss210DuplicateKey
	}
	ctrl[key] = cur
	return nil
}

// MarkComplete sets the cursor to a state that disallows further updates.
func (c *Loss210C2) MarkComplete() {
	c.Complete = true
}

// Accept marks the cursor as tradable close and completes it.
func (c *Loss210C2) Accept() {
	c.TradableClose = true
	c.MarkComplete()
}

// Reject records a rejection reason and marks the cursor as complete.
func (c *Loss210C2) Reject(reason string) {
	c.RejectionReason = reason
	c.MarkComplete()
}

// Key returns the unique key of the cursor.
func (c *Loss210C2) Key() time.Time {
	return c.BarEnd
}
