package historical

import (
	"errors"
	"fmt"
)

// KILDA21FailureRecord represents an immutable record of a failure and its resolution.
// All string fields must be non-empty. The Fixed flag indicates that the error was
// corrected; at least one boolean flag must be true for a valid record.
//
// The exported identifiers are prefixed with "KILDA21" to satisfy the task
// constraint and avoid name collisions.
//
// This type is intentionally value‑semantics, so pass-by-value is safe.
//
// The struct is serialisable if needed, but no external dependencies are
// required; all behaviour is pure.
//
// For immutability, the store logic only exposes copies.
type KILDA21FailureRecord struct {
	ID                 string
	Hypothesis         string
	Version            string
	AttemptDescription string
	FailureReceipt     string
	Counterexample     string
	CorrectedCandidate string
	Result             string
	EvidenceCategory   string
	Fixed              bool
}

// KILDA21NewFailureRecord validates input and constructs an immutable record.
func KILDA21NewFailureRecord(id, hyp, ver, attempt, receipt, counter, candidate, result, category string, fixed bool) (KILDA21FailureRecord, error) {
	if id == "" || hyp == "" || ver == "" || attempt == "" || receipt == "" || counter == "" || candidate == "" || result == "" || category == "" {
		return KILDA21FailureRecord{}, errors.New("all string fields must be non-empty")
	}
	if !fixed {
		return KILDA21FailureRecord{}, errors.New("at least one boolean flag must be true; Fixed is required")
	}
	rec := KILDA21FailureRecord{
		ID:                 id,
		Hypothesis:         hyp,
		Version:            ver,
		AttemptDescription: attempt,
		FailureReceipt:     receipt,
		Counterexample:     counter,
		CorrectedCandidate: candidate,
		Result:             result,
		EvidenceCategory:   category,
		Fixed:              fixed,
	}
	return rec, nil
}

// KILDA21RecordStore provides an immutable in‑memory storage for KILDA21FailureRecord.
// It guarantees that records cannot be mutated after storage; all mutations create
// new copies.
//
// It is intentionally simple and free from external effects.
//
// The store accepts only records with unique non‑empty IDs.
type KILDA21RecordStore struct {
	items map[string]KILDA21FailureRecord
}

// NewKILDA21RecordStore creates an empty store.
func NewKILDA21RecordStore() *KILDA21RecordStore {
	return &KILDA21RecordStore{items: make(map[string]KILDA21FailureRecord)}
}

// Add inserts a record into the store; it returns an error for duplicate or empty IDs.
func (s *KILDA21RecordStore) Add(rec KILDA21FailureRecord) error {
	if rec.ID == "" {
		return errors.New("record ID required")
	}
	if _, exists := s.items[rec.ID]; exists {
		return fmt.Errorf("record with ID %s already exists", rec.ID)
	}
	// store a copy – value semantics already guarantees immutability
	s.items[rec.ID] = rec
	return nil
}

// Get retrieves a copy of the record with the given ID, or an error if it does not exist.
func (s *KILDA21RecordStore) Get(id string) (KILDA21FailureRecord, error) {
	if rec, ok := s.items[id]; ok {
		return rec, nil
	}
	return KILDA21FailureRecord{}, fmt.Errorf("record with ID %s not found", id)
}

// List returns a slice of all stored records. Each element is a copy.
func (s *KILDA21RecordStore) List() []KILDA21FailureRecord {
	out := make([]KILDA21FailureRecord, 0, len(s.items))
	for _, rec := range s.items {
		out = append(out, rec)
	}
	return out
}
