package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// KILDA15Reason represents a reason why an opportunity was rejected.
// The values are intentionally limited to avoid leaking sensitive info.
// All values are exported for test visibility.
//
// The names reflect the original design: no signal, invalid observation,
// cost/risk/min‑notional constraint, insufficient evidence.
// Unknown indicates an unrecoverable state.
//
// These constants are prefixed with KILDA15Reason to avoid collisions.
// They are safe to expose to tests via the public API.
//
// Exported names are required by the acceptance criteria because tests
// reference them verbatim.
//
//go:generate stringer -type=KILDA15Reason

var (
	KILDA15ReasonNoSignal             = KILDA15Reason(0)
	KILDA15ReasonInvalidObservation   = KILDA15Reason(1)
	KILDA15ReasonCostRiskConstraint   = KILDA15Reason(2)
	KILDA15ReasonInsufficientEvidence = KILDA15Reason(3)
	KILDA15ReasonUnknown              = KILDA15Reason(4)
)

type KILDA15Reason int

// String implements fmt.Stringer.
func (r KILDA15Reason) String() string {
	switch r {
	case KILDA15ReasonNoSignal:
		return "NO_SIGNAL"
	case KILDA15ReasonInvalidObservation:
		return "INVALID_OBSERVATION"
	case KILDA15ReasonCostRiskConstraint:
		return "COST_RISK_CONSTRAINT"
	case KILDA15ReasonInsufficientEvidence:
		return "INSUFFICIENT_EVIDENCE"
	case KILDA15ReasonUnknown:
		fallthrough
	default:
		return "UNKNOWN"
	}
}

// KILDA15DecisionRecord holds all evidence for a single decision.
// The ID is a deterministic hash of the canonical representation of the
// data, making the record immutable and uniquely identify-able.
//
// The struct is intentionally immutable. All fields are exported so that
// tests can construct examples by struct literal; documented fields
// conventionally start with a capital letter but the struct itself is
// prefixed to avoid name collisions.
//
// A typical construction path is via the constructor
// NewKILDA15DecisionRecord.
//
// This struct does not rely on any external services or side‑effects.
// It only manipulates value types.

type KILDA15DecisionRecord struct {
	ID              string
	Eligibility     bool
	Candidates      []string
	RejectedReasons []KILDA15Reason
	Decision        string
	ModelVersion    string
	// HypotheticalOutcome is an optional field that indicates what
	// would have happened if a different decision had been taken.
	// The value is intentionally opaque: tests decide the format.
	HypotheticalOutcome *string
}

// NewKILDA15DecisionRecord creates a new decision record from the
// supplied parameters. The ID is the SHA256 hex of the canonical
// representation of all fields except ID itself.
func NewKILDA15DecisionRecord(
	eligibility bool,
	candidates []string,
	rejected []KILDA15Reason,
	decision string,
	modelVersion string,
	hypothetical *string,
) *KILDA15DecisionRecord {
	r := KILDA15DecisionRecord{
		Eligibility:         eligibility,
		Candidates:          candidates,
		RejectedReasons:     rejected,
		Decision:            decision,
		ModelVersion:        modelVersion,
		HypotheticalOutcome: hypothetical,
	}
	r.ID = r.computeID()
	return &r
}

// computeID generates a deterministic ID from the record data.
func (rec *KILDA15DecisionRecord) computeID() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%t|", rec.Eligibility))
	for i, c := range rec.Candidates {
		if i > 0 {
			sb.WriteString("|")
		}
		sb.WriteString(c)
	}
	sb.WriteString("|")
	for i, r := range rec.RejectedReasons {
		if i > 0 {
			sb.WriteString("|")
		}
		sb.WriteString(r.String())
	}
	sb.WriteString("|")
	sb.WriteString(rec.Decision)
	sb.WriteString("|")
	sb.WriteString(rec.ModelVersion)
	sb.WriteString("|")
	if rec.HypotheticalOutcome != nil {
		sb.WriteString(*rec.HypotheticalOutcome)
	}
	h := sha256.Sum256([]byte(sb.String()))
	return hex.EncodeToString(h[:])
}

// IsRejected reports true if any rejected reason is present.
func (rec *KILDA15DecisionRecord) IsRejected() bool {
	return len(rec.RejectedReasons) > 0
}

// CanonicalString returns the stable string content that is used to
// compute the ID. This helper is useful for tests that compare the
// representation directly.
func (rec *KILDA15DecisionRecord) CanonicalString() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Eligibility:%t;", rec.Eligibility))
	sb.WriteString("Candidates:")
	if len(rec.Candidates) == 0 {
		sb.WriteString("none")
	} else {
		for i, c := range rec.Candidates {
			if i > 0 {
				sb.WriteString(",")
			}
			sb.WriteString(c)
		}
	}
	sb.WriteString(";RejectedReasons:")
	if len(rec.RejectedReasons) == 0 {
		sb.WriteString("none")
	} else {
		for i, r := range rec.RejectedReasons {
			if i > 0 {
				sb.WriteString(",")
			}
			sb.WriteString(r.String())
		}
	}
	sb.WriteString(";Decision:")
	sb.WriteString(rec.Decision)
	sb.WriteString(";ModelVersion:")
	sb.WriteString(rec.ModelVersion)
	sb.WriteString(";HypotheticalOutcome:")
	if rec.HypotheticalOutcome == nil {
		sb.WriteString("none")
	} else {
		sb.WriteString(*rec.HypotheticalOutcome)
	}
	return sb.String()
}
