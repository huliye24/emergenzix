package historical

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"time"
)

// Grade indicates the integrity of a decision.
// Allowed values are S, A, B, C, D.
// S – gold, verified
// A – reliable
// B – research
// C – raw
// D – contaminated
//
// These are modeled as constants to avoid typos.
//
// NOTE: The design deliberately keeps the domain small.
//
// The ordering is important for transition rules.
// N.B. The zero value is an empty string.

type KILDNEDN08Grade string

const (
	KILDNEDN08GradeS KILDNEDN08Grade = "S"
	KILDNEDN08GradeA KILDNEDN08Grade = "A"
	KILDNEDN08GradeB KILDNEDN08Grade = "B"
	KILDNEDN08GradeC KILDNEDN08Grade = "C"
	KILDNEDN08GradeD KILDNEDN08Grade = "D"
)

// Revision holds a single immutable grading decision.
// The struct is intentionally kept simple because the historic
// state is stored elsewhere in the system.

type KILDNEDN08Revision struct {
	ID       string
	KILDNEDN08Grade    KILDNEDN08Grade
	Evidence any
	ParentID string
	Time     time.Time
}

// ErrMissingParent occurs when a transition requires a parent but one is absent.
var KILDNEDN08ErrMissingParent = errors.New("parent revision required for transition")

// ErrInvalidTransition occurs when a grade transition is not permitted.
var KILDNEDN08ErrInvalidTransition = errors.New("invalid grade transition")

// ErrDuplicateEvidence occurs when the evidence matches a previous revision.
var KILDNEDN08ErrDuplicateEvidence = errors.New("duplicate evidence")

// ErrFutureEvidence indicates that the evidence references a non‑existing parent.
var KILDNEDN08ErrFutureEvidence = errors.New("future evidence references unknown parent")

// allowedTransitions defines permissible successor grades for each grade.
var KILDNEDN08allowedTransitions = map[KILDNEDN08Grade][]KILDNEDN08Grade{
	KILDNEDN08GradeC: []KILDNEDN08Grade{KILDNEDN08GradeA},
	KILDNEDN08GradeA: []KILDNEDN08Grade{KILDNEDN08GradeS, KILDNEDN08GradeB},
	KILDNEDN08GradeS: []KILDNEDN08Grade{KILDNEDN08GradeD},
	KILDNEDN08GradeB: []KILDNEDN08Grade{},
	KILDNEDN08GradeD: []KILDNEDN08Grade{},
}

// NewRevision creates a new immutable grading revision from the parent.
// When parent is nil, the grade must be C and the revision becomes the root.
// The evidence can be any value that can be JSON marshaled.  Two revisions
// are considered different only if the evidence differs.
func KILDNEDN08NewRevision(parent *KILDNEDN08Revision, newGrade KILDNEDN08Grade, evidence any) (*KILDNEDN08Revision, error) {
	// Validate grade.
	if newGrade == "" {
		return nil, fmt.Errorf("grade must not be empty")
	}

	// Transition logic.
	if parent == nil {
		if newGrade != KILDNEDN08GradeC {
			return nil, KILDNEDN08ErrMissingParent
		}
	} else {
		// Verify transition is allowed.
		valid := false
		for _, g := range KILDNEDN08allowedTransitions[parent.KILDNEDN08Grade] {
			if g == newGrade {
				valid = true
				break
			}
		}
		if !valid {
			return nil, KILDNEDN08ErrInvalidTransition
		}

		// Duplicate evidence check.  Consider evidence duplicate if the
		// non‑parent data field matches.
		if pd := KILDNEDN08getEvidenceData(parent.Evidence); pd != "" && pd == KILDNEDN08getEvidenceData(evidence) {
			return nil, KILDNEDN08ErrDuplicateEvidence
		}

		// Future evidence: if evidence contains a ParentID that does not equal
		// parent.ID, it is considered future.
		if pID := KILDNEDN08getEvidenceParentID(evidence); pID != "" && pID != parent.ID {
			return nil, KILDNEDN08ErrFutureEvidence
		}
	}

	// Compute deterministic ID: hash of parent id, grade, serialized evidence and timestamp.
	data, _ := json.Marshal(evidence)
	var pk []byte
	if parent != nil {
		pk = []byte(parent.ID)
	} else {
		pk = []byte{}
	}
	mac := append(pk, []byte(string(newGrade))...)
	mac = append(mac, data...)

	h := sha256.Sum256(mac)

	rev := &KILDNEDN08Revision{
		ID:       fmt.Sprintf("%x", h),
		KILDNEDN08Grade:    newGrade,
		Evidence: evidence,
		Time:     time.Now(),
	}
	if parent != nil {
		rev.ParentID = parent.ID
	}
	return rev, nil
}

// getEvidenceParentID attempts to extract a ParentID field from evidence.
// It supports struct fields or map entries.
func KILDNEDN08getEvidenceParentID(evidence any) string {
	if evidence == nil {
		return ""
	}

	val := reflect.ValueOf(evidence)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() == reflect.Struct {
		f := val.FieldByName("ParentID")
		if f.IsValid() && f.Kind() == reflect.String {
			return f.String()
		}
	}

	if val.Kind() == reflect.Map {
		key := reflect.ValueOf("ParentID")
		if v := val.MapIndex(key); v.IsValid() {
			if v.Kind() == reflect.String {
				return v.String()
			}
		}
	}

	return ""
}

// getEvidenceData extracts the Data field from evidence if present.
func KILDNEDN08getEvidenceData(evidence any) string {
	if evidence == nil {
		return ""
	}

	val := reflect.ValueOf(evidence)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() == reflect.Struct {
		f := val.FieldByName("Data")
		if f.IsValid() && f.Kind() == reflect.String {
			return f.String()
		}
	}

	if val.Kind() == reflect.Map {
		key := reflect.ValueOf("Data")
		if v := val.MapIndex(key); v.IsValid() {
			if v.Kind() == reflect.String {
				return v.String()
			}
		}
	}

	return ""
}

// deepEqual performs a shallow equality check for evidence.
func KILDNEDN08deepEqual(a, b any) bool {
	return reflect.DeepEqual(a, b)
}

// StringID returns the ID of the revision or empty string if nil.
func (r *KILDNEDN08Revision) StringID() string {
	if r == nil {
		return ""
	}
	return r.ID
}
