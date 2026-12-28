package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"sync"
)

var (
	KILFE16ErrDuplicate  = errors.New("trial duplicate")
	KILFE16ErrOverBudget = errors.New("budget exceeded")
)

const (
	KILFE16MaxAttempts   = 5
	KILFE16MaxHypotheses = 3
)

// Trial represents a factor search trial instance.
type KILFE16Trial struct {
	ID           string
	Hypothesis   string
	SealedSetID  string
	EvidenceHash string
}

// Audit holds the state of all registered trials within a search family.
type KILFE16Audit struct {
	mu     sync.Mutex
	trials map[string]KILFE16Trial
	types  map[string]struct{}
}

// NewAudit creates a new, empty audit instance.
func KILFE16NewAudit() *KILFE16Audit {
	return &KILFE16Audit{trials: make(map[string]KILFE16Trial), types: make(map[string]struct{})}
}

// RegisterTrial adds a new trial to the audit, enforcing uniqueness and budget limits.
// Returns ErrDuplicate if the trial ID already exists, or ErrOverBudget if limits are exceeded.
func (a *KILFE16Audit) RegisterTrial(t KILFE16Trial) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if _, exists := a.trials[t.ID]; exists {
		return KILFE16ErrDuplicate
	}
	if len(a.trials)+1 > KILFE16MaxAttempts {
		return KILFE16ErrOverBudget
	}
	if _, exists := a.types[t.Hypothesis]; !exists {
		if len(a.types)+1 > KILFE16MaxHypotheses {
			return KILFE16ErrOverBudget
		}
		a.types[t.Hypothesis] = struct{}{}
	}
	a.trials[t.ID] = t
	return nil
}

// Result aggregates audit metrics for a search family.
type KILFE16Result struct {
	Attempts   int
	Hypotheses int
	TrialIDs   []string
	AuditHash  string
}

// Compute compiles the audit result from current trials.
func (a *KILFE16Audit) Compute() KILFE16Result {
	a.mu.Lock()
	defer a.mu.Unlock()

	ids := make([]string, 0, len(a.trials))
	for id := range a.trials {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	hash := sha256.Sum256([]byte(fmt.Sprintf("%v", ids)))
	attempts := len(a.trials)
	if attempts > 0 {
		attempts--
	}
	return KILFE16Result{
		Attempts:   attempts,
		Hypotheses: len(a.types),
		TrialIDs:   ids,
		AuditHash:  hex.EncodeToString(hash[:]),
	}
}
