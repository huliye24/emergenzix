package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// KILDNEDN07Evidence represents a synthetic evidence record.
// All identifiers are prefixed with KILDNEDN07 as required by the task.
// The struct is intentionally immutable once constructed.
// Fields are exported to allow testing and external code to inspect them.
// The Hash field stores a deterministic SHA‑256 hex string of the concatenated
// Source, Reviewer, and Timestamp values.
// The struct satisfies no interfaces and contains no side‑effects.
//
// All methods operate on immutable inputs and return new values where appropriate.
//
// The design ensures that evidence can be compared by hash and that
// independence can be assessed via simple field comparison.
//
// The naming convention prevents clash with existing identifiers.
//
// ---
// KILDNEDN07Evidence may be constructed via NewKILDNEDN07Evidence.
// ---

// KILDNEDN07Evidence is the immutable record.
type KILDNEDN07Evidence struct {
	Hash      string
	Source    string
	Reviewer  string
	Timestamp string
}

// NewKILDNEDN07Evidence creates an evidence record with a deterministic hash.
func KILDNEDN07NewKILDNEDN07Evidence(src, rev, ts string) KILDNEDN07Evidence {
	h := KILDNEDN07ComputeEvidenceHash(src, rev, ts)
	return KILDNEDN07Evidence{Hash: h, Source: src, Reviewer: rev, Timestamp: ts}
}

// KILDNEDN07ComputeEvidenceHash returns a SHA‑256 hex string of concatenated
// the provided source, reviewer, and timestamp.
func KILDNEDN07ComputeEvidenceHash(src, rev, ts string) string {
	data := src + rev + ts
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}

// Validate ensures that the record hash matches the computed hash and that
// all string fields are non‑empty.
func (e KILDNEDN07Evidence) Validate() error {
	if e.Hash == "" || e.Source == "" || e.Reviewer == "" || e.Timestamp == "" {
		return errors.New("missing evidence field")
	}
	expected := KILDNEDN07ComputeEvidenceHash(e.Source, e.Reviewer, e.Timestamp)
	if e.Hash != expected {
		return errors.New("hash mismatch")
	}
	return nil
}

// KILDNEDN07EvidenceEvaluation represents the result of a validation + independence check.
// Verdict is true if the evidence is valid and independent.
// Note contains diagnostic information.
//
// The struct is intentionally immutable.

type KILDNEDN07EvidenceEvaluation struct {
	Verdict bool
	Note    string
}

// KILDNEDN07EvaluateEvidence validates the evidence and checks independence.
// It returns KILDNEDN07EvidenceEvaluation.
// The logic is:
//  1. Verify the hash and non‑empty fields.
//  2. An evidence is considered independent if Reviewer != Source.
//  3. Verdict is true only when both validation passes and independence holds.
func KILDNEDN07EvaluateEvidence(e KILDNEDN07Evidence) KILDNEDN07EvidenceEvaluation {
	if err := e.Validate(); err != nil {
		return KILDNEDN07EvidenceEvaluation{Verdict: false, Note: err.Error()}
	}
	independent := e.Reviewer != e.Source
	if !independent {
		return KILDNEDN07EvidenceEvaluation{Verdict: false, Note: "source and reviewer are identical"}
	}
	return KILDNEDN07EvidenceEvaluation{Verdict: true, Note: "valid and independent"}
}
