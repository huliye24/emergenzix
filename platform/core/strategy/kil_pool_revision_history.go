package strategy

import "fmt"

// Transition represents a single pool transition event.
// Only fields relevant for validation and audit are included.
// All string fields are plain identifiers; empty strings are invalid.
// When Outcome is "rollback" the pool is reset.
// EvidenceIDs may be empty for UNKNOWN outcomes.
// DecisionCutoff may be empty.

type KILAP08Transition struct {
	OldRevision    string
	NewRevision    string
	Candidate      string
	Evicted        string
	ExpectedCap    int
	ActualCap      int
	Outcome        string
	EvidenceIDs    []string
	DecisionCutoff string
}

// KILPoolRevisionHistory maintains the fixed‑capacity pool state and the audit trail.
// It is append‑only – once a transition is added it should never be removed.
// The pool consists of factor identifiers and has a maximum capacity set at construction.
// No external registry or persistence is used; everything is in‑memory.

type KILAP08KILPoolRevisionHistory struct {
	capacity int
	pool     map[string]struct{}
	history  []KILAP08Transition
}

// NewKILPoolRevisionHistory creates a new revision history with the given
// maximum pool capacity. The initial pool is empty.
func KILAP08NewKILPoolRevisionHistory(capacity int) *KILAP08KILPoolRevisionHistory {
	return &KILAP08KILPoolRevisionHistory{
		capacity: capacity,
		pool:     make(map[string]struct{}),
		history:  []KILAP08Transition{},
	}
}

// AddTransition validates and appends a transition event to the audit trail.
// It returns an error if the transition is inconsistent with the current
// pool state or the provided capacity constraints. For a "rollback" outcome the
// pool is cleared regardless of the candidate or evicted fields.
func (h *KILAP08KILPoolRevisionHistory) AddTransition(t KILAP08Transition) error {
	// Basic guarding of empty identifiers – ensure we have a parent pointer.
	if t.OldRevision == "" || t.NewRevision == "" || t.Outcome == "" {
		return fmt.Errorf("transition must include OldRevision, NewRevision and Outcome")
	}

	// Parent continuity check: subsequent transitions must reference the
	// previous event's NewRevision as their OldRevision.
	if len(h.history) > 0 {
		prev := h.history[len(h.history)-1]
		if t.OldRevision != prev.NewRevision {
			return fmt.Errorf("parent hash mismatch: expected %s, got %s", prev.NewRevision, t.OldRevision)
		}
	}

	// Capacity check: ExpectedCap must match the history's capacity.
	if t.ExpectedCap != h.capacity {
		return fmt.Errorf("expected capacity %d does not match history capacity %d", t.ExpectedCap, h.capacity)
	}

	switch t.Outcome {
	case "rollback":
		// A rollback clears the pool. All other fields are ignored.
		h.pool = make(map[string]struct{})
		t.ActualCap = 0
		h.history = append(h.history, t)
		return nil
	case "accepted", "rejected", "UNKNOWN":
		// Proceed with add/evict logic.
	default:
		return fmt.Errorf("unknown outcome %s", t.Outcome)
	}

	// Ensure candidate is present.
	if t.Candidate == "" {
		return fmt.Errorf("candidate must be provided for accepted/rejected outcomes")
	}

	// Handle eviction or addition.
	if t.Evicted != "" {
		// Eviction: ensure evicted is present in the pool.
		if _, ok := h.pool[t.Evicted]; !ok {
			return fmt.Errorf("cannot evict %s: not in pool", t.Evicted)
		}
		// Remove evicted factor.
		delete(h.pool, t.Evicted)
		// Ensure candidate is not already present after eviction.
		if _, ok := h.pool[t.Candidate]; ok {
			return fmt.Errorf("candidate %s already in pool", t.Candidate)
		}
		// Add new candidate.
		h.pool[t.Candidate] = struct{}{}
	} else {
		// Addition path.
		if _, ok := h.pool[t.Candidate]; ok {
			return fmt.Errorf("candidate %s already in pool", t.Candidate)
		}
		if len(h.pool)+1 > h.capacity {
			return fmt.Errorf("capacity overflow: pool size %d exceeds capacity %d", len(h.pool)+1, h.capacity)
		}
		h.pool[t.Candidate] = struct{}{}
	}

	// After applying event, pool size should match the reported ActualCap.
	if len(h.pool) != t.ActualCap {
		return fmt.Errorf("actual capacity %d does not match pool size %d", t.ActualCap, len(h.pool))
	}

	h.history = append(h.history, t)
	return nil
}

// Summary returns a textual audit summary of all transitions in order.
func (h *KILAP08KILPoolRevisionHistory) Summary() string {
	s := ""
	for i, t := range h.history {
		s += fmt.Sprintf("%d: %s -> %s | Candidate: %s | Evicted: %s | Outcome: %s | Evidence: %v\n", i, t.OldRevision, t.NewRevision, t.Candidate, t.Evicted, t.Outcome, t.EvidenceIDs)
	}
	return s
}

// PoolSnapshot returns a copy of the current pool state for inspection.
func (h *KILAP08KILPoolRevisionHistory) PoolSnapshot() []string {
	res := make([]string, 0, len(h.pool))
	for k := range h.pool {
		res = append(res, k)
	}
	return res
}

// IterCount returns the number of transition events recorded.
func (h *KILAP08KILPoolRevisionHistory) IterCount() int {
	return len(h.history)
}

// LastTransition returns the last recorded transition or nil if none.
func (h *KILAP08KILPoolRevisionHistory) LastTransition() *KILAP08Transition {
	if len(h.history) == 0 {
		return nil
	}
	return &h.history[len(h.history)-1]
}

// Reset clears the history and the pool; for testing convenience only.
func (h *KILAP08KILPoolRevisionHistory) Reset() {
	h.pool = make(map[string]struct{})
	h.history = []KILAP08Transition{}
}
