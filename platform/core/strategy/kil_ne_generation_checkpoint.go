package strategy

// GenerationCheckpoint manages immutably registered generation candidates
// and aggregates trial receipts.
// It is intentionally simple, deterministic, and free of external dependencies.
// The implementation follows the KIL‑NE v0 contract specification.

import (
	"errors"
	"fmt"
)

// CandidateID uniquely identifies a candidate generation.
type KILNE07CandidateID string

// GenerationID uniquely identifies the overall generation context.
type KILNE07GenerationID string

// ReceiptStatus represents the outcome of a candidate trial.
type KILNE07ReceiptStatus int

const (
	// StatusUnknown indicates that no receipt has yet been recorded.
	KILNE07StatusUnknown KILNE07ReceiptStatus = iota
	// StatusInvalid indicates the trial failed or was deemed invalid.
	KILNE07StatusInvalid
	// StatusTimeout indicates the trial timeout.
	KILNE07StatusTimeout
	// StatusAccepted indicates the trial succeeded.
	KILNE07StatusAccepted
)

// Candidate holds immutable metadata about a candidate.
type KILNE07Candidate struct {
	// ID is the unique identifier for this candidate.
	ID KILNE07CandidateID
	// Seed is the input seed used to produce this candidate.
	Seed int64
	// Parent is the generation (or other candidate) ID that produced this one.
	Parent KILNE07GenerationID
	// Manifest holds a fixed digest representing the candidate's content.
	Manifest string
	// Budget is the amount of work budget allocated to this candidate.
	Budget int64
}

// GenerationCheckpoint keeps track of registered candidates and the late
// receipts that report whether each candidate produced a valid result.
// All data is stored in maps keyed by candidate ID.
// The design favors simplicity and strict immutability.
//
// The contract requires rejecting multiple registrations of the same ID,
// duplicate or missing receipts, and tracking status per candidate.
// It also enforces that once all planned slots have a terminal state
// (accepted, timeout, invalid, or explicitly marked unknown) the generation
// can be considered advanced.
//
// No global state or external calls are used; refer to
// kil_ne_generation_checkpoint_test.go for test harness.

type KILNE07GenerationCheckpoint struct {
	candidates map[KILNE07CandidateID]KILNE07Candidate
	receipts   map[KILNE07CandidateID]KILNE07ReceiptStatus
}

// NewGenerationCheckpoint creates an empty checkpoint instance.
func KILNE07NewGenerationCheckpoint() *KILNE07GenerationCheckpoint {
	return &KILNE07GenerationCheckpoint{
		candidates: make(map[KILNE07CandidateID]KILNE07Candidate),
		receipts:   make(map[KILNE07CandidateID]KILNE07ReceiptStatus),
	}
}

// Register registers a new candidate. It rejects if the ID already exists
// or if any mandatory field is invalid.
func (g *KILNE07GenerationCheckpoint) Register(c KILNE07Candidate) error {
	if c.ID == "" {
		return errors.New("candidate ID is required")
	}
	if c.Manifest == "" {
		return errors.New("candidate manifest is required")
	}
	if c.Budget <= 0 {
		return errors.New("candidate budget must be positive")
	}
	if _, exists := g.candidates[c.ID]; exists {
		return fmt.Errorf("candidate already registered: %s", c.ID)
	}
	g.candidates[c.ID] = c
	return nil
}

// RecordReceipt records the outcome of a candidate trial. It must be
// invoked after Register for that candidate. Duplicate receipts are
// rejected and result values are validated.
func (g *KILNE07GenerationCheckpoint) RecordReceipt(id KILNE07CandidateID, seed int64, status KILNE07ReceiptStatus) error {
	c, exists := g.candidates[id]
	if !exists {
		return fmt.Errorf("candidate not registered: %s", id)
	}
	if c.Seed != seed {
		return fmt.Errorf("seed mismatch for candidate %s", id)
	}
	if _, seen := g.receipts[id]; seen {
		return fmt.Errorf("duplicate receipt for candidate %s", id)
	}
	// Only allow terminal status.
	if status == KILNE07StatusUnknown {
		return errors.New("receipt status cannot be unknown")
	}
	g.receipts[id] = status
	return nil
}

// Status returns the receipt status for a candidate and whether one exists.
func (g *KILNE07GenerationCheckpoint) Status(id KILNE07CandidateID) (KILNE07ReceiptStatus, bool) {
	s, ok := g.receipts[id]
	return s, ok
}

// IsComplete reports whether all registered candidates have a terminal receipt.
func (g *KILNE07GenerationCheckpoint) IsComplete() bool {
	if len(g.candidates) == 0 {
		return true
	}
	for id := range g.candidates {
		if _, ok := g.receipts[id]; !ok {
			return false
		}
	}
	return true
}

// Summary aggregates counts of each status across all candidates.
func (g *KILNE07GenerationCheckpoint) Summary() map[KILNE07ReceiptStatus]int {
	m := map[KILNE07ReceiptStatus]int{}
	for _, s := range g.receipts {
		m[s]++
	}
	return m
}

// String gives a simple human‑readable representation of the checkpoint.
func (g *KILNE07GenerationCheckpoint) String() string {
	// Not required for tests, but helpful for debugging.
	return fmt.Sprintf("GenCheckpoint %d candidates, %d receipts", len(g.candidates), len(g.receipts))
}

// For unit test purposes only: convert status to string.
func KILNE07statusString(s KILNE07ReceiptStatus) string {
	switch s {
	case KILNE07StatusUnknown:
		return "unknown"
	case KILNE07StatusInvalid:
		return "invalid"
	case KILNE07StatusTimeout:
		return "timeout"
	case KILNE07StatusAccepted:
		return "accepted"
	default:
		return "?"
	}
}
