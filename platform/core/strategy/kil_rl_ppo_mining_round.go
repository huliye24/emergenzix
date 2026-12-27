package strategy

import (
	"errors"
	"fmt"
	"sync"
)

// KILRL25RoundID and KILRL25ReceiptID are internal identifiers.
type KILRL25RoundID string
type KILRL25ReceiptID string

// KILRL25Round represents a mining round's meta information.
type KILRL25Round struct {
	ID            KILRL25RoundID
	Parent        KILRL25RoundID // zero if top level
	PoolVersion   int
	PolicyVersion int
	TrialBudget   int
	MaxEpochs     int
	Closed        bool
}

// KILRL25Receipt represents a collected candidate evaluation.
type KILRL25Receipt struct {
	ID             KILRL25ReceiptID
	KILRL25RoundID KILRL25RoundID
	Reward         float64
	Error          string // empty if no error
}

// KILRL25Auditor holds state for rounds and receipts.
// It enforces no duplicate receipts, round closure, and policy version ordering.
// In a real system this would persist to disk; here it is in-memory.
// For crash-reresume we can rebuild KILRL25Auditor from a list of receipts.

type KILRL25Auditor struct {
	mu         sync.Mutex
	rounds     map[KILRL25RoundID]*KILRL25Round
	receipts   map[KILRL25ReceiptID]*KILRL25Receipt
	roundOrder []KILRL25RoundID // to enforce order of rounds
}

// NewKILRL25Auditor constructs an empty auditor.
func NewKILRL25Auditor() *KILRL25Auditor {
	return &KILRL25Auditor{rounds: make(map[KILRL25RoundID]*KILRL25Round), receipts: make(map[KILRL25ReceiptID]*KILRL25Receipt)}
}

// NewRound creates a new round if the parent round is closed or nil.
func (a *KILRL25Auditor) NewRound(id KILRL25RoundID, parent KILRL25RoundID, poolVer, policyVer, budget, epochs int) (*KILRL25Round, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if parent != "" {
		p, ok := a.rounds[parent]
		if !ok {
			return nil, fmt.Errorf("parent round %s not found", parent)
		}
		// Allow creation if parent is closed or policy is strictly greater than parent's policy
		if !p.Closed {
			return nil, fmt.Errorf("parent round %s not closed yet", parent)
		}
	}
	if _, exists := a.rounds[id]; exists {
		return nil, fmt.Errorf("round %s already exists", id)
	}
	// policy version must be greater than previous best
	if len(a.roundOrder) > 0 {
		last := a.rounds[a.roundOrder[len(a.roundOrder)-1]]
		if policyVer <= last.PolicyVersion {
			return nil, fmt.Errorf("policy version %d not higher than previous %d", policyVer, last.PolicyVersion)
		}
	}
	r := &KILRL25Round{ID: id, Parent: parent, PoolVersion: poolVer, PolicyVersion: policyVer, TrialBudget: budget, MaxEpochs: epochs}
	a.rounds[id] = r
	a.roundOrder = append(a.roundOrder, id)
	return r, nil
}

// CloseRound flags the round as closed. Should be called after all receipts processed.
func (a *KILRL25Auditor) CloseRound(id KILRL25RoundID) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	r, ok := a.rounds[id]
	if !ok {
		return fmt.Errorf("round %s not found", id)
	}
	if r.Closed {
		return fmt.Errorf("round %s already closed", id)
	}
	r.Closed = true
	return nil
}

// RecordReceipt records a candidate result. Rejects duplicates and receipts for non-existent rounds.
func (a *KILRL25Auditor) RecordReceipt(re *KILRL25Receipt) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, exists := a.receipts[re.ID]; exists {
		return fmt.Errorf("duplicate receipt %s", re.ID)
	}
	if _, ok := a.rounds[re.KILRL25RoundID]; !ok {
		return fmt.Errorf("round %s not found for receipt %s", re.KILRL25RoundID, re.ID)
	}
	a.receipts[re.ID] = re
	return nil
}

// ValidateRound ensures all receipts are present for epochs and no errors if required.
// Returns error if round incomplete or has errors.
func (a *KILRL25Auditor) ValidateRound(id KILRL25RoundID) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	r, ok := a.rounds[id]
	if !ok {
		return fmt.Errorf("round %s not found", id)
	}
	if !r.Closed {
		return fmt.Errorf("round %s not closed yet", id)
	}
	// count receipts for this round
	cnt := 0
	for _, rec := range a.receipts {
		if rec.KILRL25RoundID == id {
			cnt++
			if rec.Error != "" {
				return fmt.Errorf("receipt %s has error: %s", rec.ID, rec.Error)
			}
		}
	}
	if cnt < r.MaxEpochs {
		return fmt.Errorf("insufficient receipts: %d/%d", cnt, r.MaxEpochs)
	}
	return nil
}

// KILRL25RebuildFromReceipts rebuilds an auditor state from a slice of receipts. Useful for crash resume.
func KILRL25RebuildFromReceipts(recs []*KILRL25Receipt) *KILRL25Auditor {
	a := NewKILRL25Auditor()
	for _, r := range recs {
		a.receipts[r.ID] = r
		// create round placeholder if missing
		if _, ok := a.rounds[r.KILRL25RoundID]; !ok {
			a.rounds[r.KILRL25RoundID] = &KILRL25Round{ID: r.KILRL25RoundID}
		}
	}
	return a
}

// Errors for convenience
var KILRL25ErrDuplicateReceipt = errors.New("duplicate receipt")
var KILRL25ErrRoundNotClosed = errors.New("round not closed")
