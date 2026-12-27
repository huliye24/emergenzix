package historical

import (
	"errors"
	"fmt"
	"sync"
)

// Grade types for records. Only S,A,B,C,D are valid.
const (
	KILDNEDN10GradeS = 'S'
	KILDNEDN10GradeA = 'A'
	KILDNEDN10GradeB = 'B'
	KILDNEDN10GradeC = 'C'
	KILDNEDN10GradeD = 'D'
)

// KILDNEDN10Record represents a data record in isolation/review lifecycle.
// The struct is intentionally minimal and immutable once published.
// Each exported field is prefixed KILDNEDN10 to meet naming conventions.
// All public functions are also prefixed.

type KILDNEDN10Record struct {
	KILDNEDN10ID       string
	KILDNEDN10Version  int
	KILDNEDN10Grade    rune
	KILDNEDN10Reason   string
	KILDNEDN10Evidence []string
}

// KILDNEDN10ReviewQueue holds records in memory pending or reviewed.
type KILDNEDN10ReviewQueue struct {
	mu    sync.RWMutex
	items map[string]*KILDNEDN10Record
}

// NewKILDNEDN10ReviewQueue creates an empty queue.
func NewKILDNEDN10ReviewQueue() *KILDNEDN10ReviewQueue {
	return &KILDNEDN10ReviewQueue{items: make(map[string]*KILDNEDN10Record)}
}

func kildnedn10RecordKey(id string, version int) string {
	return fmt.Sprintf("%s@%d", id, version)
}

// KILDNEDN10IsValidGrade checks the grade is one of the allowed.
func KILDNEDN10IsValidGrade(g rune) bool {
	switch g {
	case KILDNEDN10GradeS, KILDNEDN10GradeA, KILDNEDN10GradeB, KILDNEDN10GradeC, KILDNEDN10GradeD:
		return true
	default:
		return false
	}
}

// KILDNEDN10NewRecord validates and constructs a new record.
func KILDNEDN10NewRecord(id string, version int, grade rune, reason string, evidence []string) (*KILDNEDN10Record, error) {
	if id == "" {
		return nil, errors.New("id is empty")
	}
	if version <= 0 {
		return nil, errors.New("version must be > 0")
	}
	if !KILDNEDN10IsValidGrade(grade) {
		return nil, fmt.Errorf("invalid grade %c", grade)
	}
	if grade == KILDNEDN10GradeD && len(evidence) == 0 {
		return nil, errors.New("quarantined record requires evidence")
	}
	return &KILDNEDN10Record{KILDNEDN10ID: id, KILDNEDN10Version: version, KILDNEDN10Grade: grade, KILDNEDN10Reason: reason, KILDNEDN10Evidence: evidence}, nil
}

// KILDNEDN10Add adds a record to the queue. Duplicate id/version is rejected.
func (q *KILDNEDN10ReviewQueue) KILDNEDN10Add(rec *KILDNEDN10Record) error {
	k := kildnedn10RecordKey(rec.KILDNEDN10ID, rec.KILDNEDN10Version)
	q.mu.Lock()
	defer q.mu.Unlock()
	if _, exists := q.items[k]; exists {
		return fmt.Errorf("record already exists for key %s", k)
	}
	q.items[k] = rec
	return nil
}

// KILDNEDN10Get retrieves a record by id/version.
func (q *KILDNEDN10ReviewQueue) KILDNEDN10Get(id string, version int) (*KILDNEDN10Record, bool) {
	k := kildnedn10RecordKey(id, version)
	q.mu.RLock()
	defer q.mu.RUnlock()
	rec, ok := q.items[k]
	return rec, ok
}

// KILDNEDN10Resolve processes a quarantined record and adds a new version signifying correction.
// The original record must exist and have grade D. The newRecord must have a higher version.
// The newGrade must be one of S,A,B,C (not D) and evidence must be non-empty.
func (q *KILDNEDN10ReviewQueue) KILDNEDN10Resolve(oldID string, oldVer int, newRec *KILDNEDN10Record) error {
	// Validate new record
	if newRec == nil {
		return errors.New("new record is nil")
	}
	oldKey := kildnedn10RecordKey(oldID, oldVer)
	q.mu.Lock()
	defer q.mu.Unlock()
	oldRec, ok := q.items[oldKey]
	if !ok {
		return fmt.Errorf("original record not found for key %s", oldKey)
	}
	if oldRec.KILDNEDN10Grade != KILDNEDN10GradeD {
		return fmt.Errorf("original record grade is not quarantined (%c)", oldRec.KILDNEDN10Grade)
	}
	if newRec.KILDNEDN10Grade == KILDNEDN10GradeD {
		return errors.New("resolving record cannot stay D")
	}
	if !KILDNEDN10IsValidGrade(newRec.KILDNEDN10Grade) {
		return errors.New("invalid grade for resolved record")
	}
	if newRec.KILDNEDN10Version <= oldRec.KILDNEDN10Version {
		return errors.New("new record must have higher version")
	}
	if len(newRec.KILDNEDN10Evidence) == 0 {
		return errors.New("resolved record requires evidence")
	}
	newKey := kildnedn10RecordKey(newRec.KILDNEDN10ID, newRec.KILDNEDN10Version)
	if _, exists := q.items[newKey]; exists {
		return fmt.Errorf("record already exists for key %s", newKey)
	}
	q.items[newKey] = newRec
	return nil
}
