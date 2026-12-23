package strategy

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// KSLCutoffReceipt validates evidence receipts against a cutoff time, ensuring
type KSLCutoffReceipt struct {
	cutoff time.Time
	mu     sync.Mutex
	recs   map[string]*receiptRecord
}

type receiptRecord struct {
	ts       time.Time
	decision string
}

// NewKSLCutoffReceipt creates an instance with the specified cutoff timestamp.
func NewKSLCutoffReceipt(cutoff time.Time) *KSLCutoffReceipt {
	return &KSLCutoffReceipt{cutoff: cutoff, recs: make(map[string]*receiptRecord)}
}

// AddReceipt registers a new receipt. It rejects duplicate identifiers, late
// receipts (timestamps after the cutoff), and attempts to rewrite existing
// records with new data. All fields are required.
func (kr *KSLCutoffReceipt) AddReceipt(id string, ts time.Time, decision string) error {
	if id == "" {
		return errors.New("receipt id is required")
	}
	if decision == "" {
		return errors.New("decision is required")
	}
	if ts.IsZero() {
		return errors.New("timestamp is required")
	}
	if ts.After(kr.cutoff) {
		return fmt.Errorf("receipt timestamp %v after cutoff %v", ts, kr.cutoff)
	}

	kr.mu.Lock()
	defer kr.mu.Unlock()

	if existing, ok := kr.recs[id]; ok {
		if existing.ts != ts || existing.decision != decision {
			return fmt.Errorf("rewriting receipt %s: existing=%v/%s, new=%v/%s", id, existing.ts, existing.decision, ts, decision)
		}
		// Duplicate identical record – ignore
		return nil
	}
	kr.recs[id] = &receiptRecord{ts: ts, decision: decision}
	return nil
}

// Get returns the stored record for an identifier, if present.
func (kr *KSLCutoffReceipt) Get(id string) (time.Time, string, bool) {
	kr.mu.Lock()
	defer kr.mu.Unlock()
	if r, ok := kr.recs[id]; ok {
		return r.ts, r.decision, true
	}
	return time.Time{}, "", false
}

// Exists reports whether a receipt for the given id has been recorded.
func (kr *KSLCutoffReceipt) Exists(id string) bool {
	kr.mu.Lock()
	defer kr.mu.Unlock()
	_, ok := kr.recs[id]
	return ok
}
