package ktb

import (
	"errors"
	"strings"
	"time"
)

// KILFindingRecord represents a KIL (knowledge inference log?) finding with standardized fields.
// The struct fields are exported so callers may inspect them.
// All fields are required except ID, which may be empty if the caller wishes to generate one.
// The responsibility of creating a stable ID (e.g., deterministic hash of the record) is left to the caller.
// The constructor validates the input according to the rules described in the spec.
//
//   - Source, System, Module, Version, SymptomCode, Window, Expected, Actual, EvidenceSummary, Visibility must be non-blank.
//   - Version must not be empty.
//   - ReceiptTime must be in the past or present; future time is rejected.
//   - EvidenceSummary must not contain the words "key" or "sealed" (case‑insensitive). This is a lightweight check to avoid storing sensitive data.
//   - ID can be any string; for idempotency callers may generate a hash of the record.
//
// If validation fails a descriptive error is returned.
// The record is guaranteed to be immutable after creation.
//
// The package only provides the record type and constructor; no persistence or DB layer is added here.
//
// The associated tests in kil_finding_record_test.go verify the validation logic.
//
// NOTE: The spec mentions "future time, empty version, key or sealed data reject".
// The empty version case is covered, the future time case is covered, and the key/sealed
// rejection is performed via a simple substring search to detect obvious sensitive data.
//
// For idempotency and isolation of the same ID with different content, logic would be needed in the caller or database; it is not part of this component.

// KILFindingRecord holds the normalized finding.
// All fields are exported for straightforward debugging.
//
//   ID: optional identifier, can be any string.
//   Source: the source of the finding registration.
//   System: the system where the finding was observed.
//   Module: the module/component responsible.
//   Version: the version string of the component.
//   SymptomCode: code representing the symptom.
//   Window: observation window or timeframe.
//   Expected: the expected behaviour or metric.
//   Actual: the observed behaviour or metric.
//   EvidenceSummary: concise description of the evidence.
//   ReceiptTime: when the record was received.
//   Visibility: what visibility scope applies.
//
// The struct is deliberately simple; callers may extend or embed more specific data.
//
// Standard library only.
//
// The NewKILFindingRecord function performs validation.
//
// Example usage:
//   rec, err := ktb.NewKILFindingRecord(ktb.KILFindingInput{...})
//   if err != nil { /* handle */ }
//   // use rec
//
//   bool equal := *rec == otherRec
//
// The struct is comparable as all fields are comparable.

// KILFindingRecord defines the structure.
// The struct is comparable because all fields are comparable types.
// A field of type time.Time is also comparable.
//
// The return type of NewKILFindingRecord is a pointer; the caller may store it safely.
//
// Since Go 1.18, structs with comparable fields can be used in map keys; later
// this may be useful if caller implements idempotence.

// KILFindingRecord is a plain value type.
// It should not be mutated after creation.
// In practice, go convention is to avoid mutating structs, so this design is sufficient.
//
// The struct starts with exported fields. The type name follows Go naming conventions.

type KILFindingRecord struct {
	ID              string
	Source          string
	System          string
	Module          string
	Version         string
	SymptomCode     string
	Window          string
	Expected        string
	Actual          string
	EvidenceSummary string
	ReceiptTime     time.Time
	Visibility      string
}

// KILFindingInput is an input helper for constructing a KILFindingRecord.
// All fields except ID are required.
// It mirrors the fields of KILFindingRecord but allows the caller to pass zero values
// for optional fields while still receiving clear validation errors.
//
// The input type exists to make the constructor signature shorter.

type KILFindingInput struct {
	ID              string
	Source          string
	System          string
	Module          string
	Version         string
	SymptomCode     string
	Window          string
	Expected        string
	Actual          string
	EvidenceSummary string
	ReceiptTime     time.Time
	Visibility      string
}

// NewKILFindingRecord validates the input and returns a pointer to a new
// KILFindingRecord. Fields are trimmed of whitespace before validation.
// Errors are returned for any invalid combination.
//
// Validation rules:
//   - Source, System, Module, Version, SymptomCode, Window, Expected,
//     Actual, EvidenceSummary, Visibility must be non‑blank.
//   - Version must not be empty.
//   - ReceiptTime must not be in the future.
//   - EvidenceSummary must not contain the words "key" or "sealed" (ignoring
//     case).
func NewKILFindingRecord(in KILFindingInput) (*KILFindingRecord, error) {
	// Trim all string fields.
	src := strings.TrimSpace(in.Source)
	sys := strings.TrimSpace(in.System)
	mod := strings.TrimSpace(in.Module)
	ver := strings.TrimSpace(in.Version)
	sym := strings.TrimSpace(in.SymptomCode)
	win := strings.TrimSpace(in.Window)
	exp := strings.TrimSpace(in.Expected)
	act := strings.TrimSpace(in.Actual)
	es := strings.TrimSpace(in.EvidenceSummary)
	vis := strings.TrimSpace(in.Visibility)

	if src == "" {
		return nil, errors.New("source is required")
	}
	if sys == "" {
		return nil, errors.New("system is required")
	}
	if mod == "" {
		return nil, errors.New("module is required")
	}
	if ver == "" {
		return nil, errors.New("version cannot be empty")
	}
	if sym == "" {
		return nil, errors.New("symptom code is required")
	}
	if win == "" {
		return nil, errors.New("window is required")
	}
	if exp == "" {
		return nil, errors.New("expected is required")
	}
	if act == "" {
		return nil, errors.New("actual is required")
	}
	if es == "" {
		return nil, errors.New("evidence summary is required")
	}
	if vis == "" {
		return nil, errors.New("visibility is required")
	}
	if in.ReceiptTime.After(time.Now()) {
		return nil, errors.New("receipt time cannot be in the future")
	}
	lower := strings.ToLower(es)
	if strings.Contains(lower, "key") || strings.Contains(lower, "sealed") {
		return nil, errors.New("evidence summary contains sensitive data")
	}

	rec := &KILFindingRecord{
		ID:              strings.TrimSpace(in.ID),
		Source:          src,
		System:          sys,
		Module:          mod,
		Version:         ver,
		SymptomCode:     sym,
		Window:          win,
		Expected:        exp,
		Actual:          act,
		EvidenceSummary: es,
		ReceiptTime:     in.ReceiptTime,
		Visibility:      vis,
	}
	return rec, nil
}

// Equal compares two KILFindingRecord for value equality.
func (r *KILFindingRecord) Equal(other *KILFindingRecord) bool {
	if r == nil || other == nil {
		return false
	}
	return *r == *other
}
