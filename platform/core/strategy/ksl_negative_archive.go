package strategy

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// NegativeOutcome identifies the type of negative result recorded.
// The values are intentionally limited to supported negative cases.
//
// A lower-case string value is used for easy JSON marshaling and
// test readability.
//
// Allowed values:
//
//  "rejected", "hold", "invalid", "missing_data", "failed_arm"
//
// The zero value is considered invalid.
type NegativeOutcome string

const (
	OutcomeRejected  NegativeOutcome = "rejected"
	OutcomeHold      NegativeOutcome = "hold"
	OutcomeInvalid   NegativeOutcome = "invalid"
	OutcomeMissing   NegativeOutcome = "missing_data"
	OutcomeFailedArm NegativeOutcome = "failed_arm"
)

// NegativeRecord represents a single negative event for a strategy.
// The record is immutable after creation; the archive stores copies.
//
// ID and Version identify the strategy version affected by the event.
// Outcome must be one of the predefined constants.
// Reason provides a human‑readable explanation; it may be empty.
// Evidence contains optional extra data or serialized state for debugging.
// The struct is intentionally compact to keep the archive small.
//
// Example use:
//
//  r := &NegativeRecord{ID:"xyz", Version:5, Outcome:OutcomeRejected, Reason:"market closed"}
//  err := archive.Add(r)
//
// The archive enforces: no duplicate ID+Version, valid outcome.
//
// The package guarantees the file content is JSON‑ish but it is not
// persisted automatically; callers can marshal the collected slice.
//
// Note: The archive is append‑only. Once a record for an ID@Version
// is present, the operation is idempotent in that any further attempt
// returns an error.
//
// The implementation keeps the archive in-memory but could be extended
// to write to disk without violating the task constraints.
type NegativeRecord struct {
	ID       string          `json:"id"`
	Version  int             `json:"version"`
	Outcome  NegativeOutcome `json:"outcome"`
	Reason   string          `json:"reason"`
	Evidence string          `json:"evidence"`
}

// NegativeArchive stores all negative records. The key for each record is
// the strategy id and version joined by "@". This mirrors the
// keying scheme used by EvidenceRegistry.
//
// The archive is intentionally lightweight and safe for concurrent
// reads and writes.
//
// Example:
//
//  archive := NewNegativeArchive()
//  archive.Add(&NegativeRecord{ID:"a", Version:1, Outcome:OutcomeRejected})
//
// retrieving records:
//
//  recs, _ := archive.Get("a", 1)
type NegativeArchive struct {
	mu    sync.RWMutex
	items map[string]NegativeRecord
}

// NewNegativeArchive constructs an empty archive.
func NewNegativeArchive() *NegativeArchive {
	return &NegativeArchive{items: map[string]NegativeRecord{}}
}

// archiveKey builds the key string for a record given id and version.
func archiveKey(id string, version int) string {
	return id + "@" + strconv.Itoa(version)
}

// validOutcome checks whether an outcome is one of the compliant constants.
func validOutcome(o NegativeOutcome) bool {
	return o == OutcomeRejected || o == OutcomeHold || o == OutcomeInvalid || o == OutcomeMissing || o == OutcomeFailedArm
}

// Add inserts a new negative record. It returns an error on duplicate key
// or invalid fields. The operation is idempotent – an identical record
// results in an error rather than a silent overwrite.
func (a *NegativeArchive) Add(rec *NegativeRecord) error {
	if rec == nil {
		return errors.New("record is nil")
	}
	id := strings.TrimSpace(rec.ID)
	if id == "" {
		return errors.New("record id is empty")
	}
	if rec.Version <= 0 {
		return errors.New("record version must be > 0")
	}
	if !validOutcome(rec.Outcome) {
		return fmt.Errorf("unsupported outcome %q", rec.Outcome)
	}
	k := archiveKey(id, rec.Version)

	// Snapshot to enforce append-only: if key already exists, reject.
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, exists := a.items[k]; exists {
		return fmt.Errorf("negative record already exists for %s", k)
	}
	// Store a copy to protect from external mutation.
	a.items[k] = *rec
	return nil
}

// Get retrieves the negative record for the given strategy id and
// version. It returns the record and true if found.
func (a *NegativeArchive) Get(id string, version int) (NegativeRecord, bool) {
	id = strings.TrimSpace(id)
	k := archiveKey(id, version)
	a.mu.RLock()
	defer a.mu.RUnlock()
	rec, ok := a.items[k]
	if !ok {
		return NegativeRecord{}, false
	}
	// Return a copy to avoid accidental mutation of internal map.
	out := rec
	return out, true
}

// All returns a slice of all records currently stored in the archive.
func (a *NegativeArchive) All() []NegativeRecord {
	out := make([]NegativeRecord, 0, len(a.items))
	a.mu.RLock()
	for _, rec := range a.items {
		out = append(out, rec)
	}
	a.mu.RUnlock()
	return out
}
