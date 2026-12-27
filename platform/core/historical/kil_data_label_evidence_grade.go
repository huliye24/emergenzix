package historical

import (
	"fmt"
	"strings"
)

// KILDA06LabelEvidenceGrade represents the verification level of training
// labels. The grading scheme is designed to distinguish between
// independently verifiable evidence sources.
//
// The values are deliberately spelled out and immutable. The enum is
// string-backed so that JSON marshaling and debugging output are
// intelligible.
//
// Note: The grade "GenericConfidence" is reserved as an internal marker
// and is considered invalid for public use. Any attempt to parse or
// validate this value will result in an error.

type KILDA06LabelEvidenceGrade string

// Grade constants. The string values are canonical and used for
// parsing and display.
const (
	// KILDA06EvidenceGradeMathReference indicates an evidence source that
	// references a mathematical derivation or theorem.
	KILDA06EvidenceGradeMathReference KILDA06LabelEvidenceGrade = "math_reference"

	// KILDA06EvidenceGradeMeasuredOutcome indicates a frozen empirical
	// result from an experiment or observation.
	KILDA06EvidenceGradeMeasuredOutcome KILDA06LabelEvidenceGrade = "measured_outcome"

	// KILDA06EvidenceGradeHumanEvidence indicates a label backed by a
	// separately reviewed human judgment.
	KILDA06EvidenceGradeHumanEvidence KILDA06LabelEvidenceGrade = "human_evidence"

	// KILDA06EvidenceGradeModelProposal indicates a heuristic or model‑based
	// suggestion that has not yet been confirmed by external evidence.
	KILDA06EvidenceGradeModelProposal KILDA06LabelEvidenceGrade = "model_proposal"

	// KILDA06EvidenceGradeUnknown indicates that no verifiable evidence is
	// available.
	KILDA06EvidenceGradeUnknown KILDA06LabelEvidenceGrade = "unknown"

	// KILDA06EvidenceGradeGenericConfidence is an internal sentinel value
	// that is considered invalid for public usage.
	KILDA06EvidenceGradeGenericConfidence KILDA06LabelEvidenceGrade = "generic_confidence"
)

// KILDA06ParseEvidenceGrade converts a case‑insensitive string into a
// KILDA06LabelEvidenceGrade. The function trims whitespace and maps
// canonical names to the corresponding constants. An error is returned for
// unknown or reserved values (e.g. "generic_confidence").
func KILDA06ParseEvidenceGrade(s string) (KILDA06LabelEvidenceGrade, error) {
	switch s = kilda06Normalize(s); s {
	case string(KILDA06EvidenceGradeMathReference):
		return KILDA06EvidenceGradeMathReference, nil
	case string(KILDA06EvidenceGradeMeasuredOutcome):
		return KILDA06EvidenceGradeMeasuredOutcome, nil
	case string(KILDA06EvidenceGradeHumanEvidence):
		return KILDA06EvidenceGradeHumanEvidence, nil
	case string(KILDA06EvidenceGradeModelProposal):
		return KILDA06EvidenceGradeModelProposal, nil
	case string(KILDA06EvidenceGradeUnknown):
		return KILDA06EvidenceGradeUnknown, nil
	case string(KILDA06EvidenceGradeGenericConfidence):
		return "", kilda06ErrInvalidGrade
	default:
		return "", kilda06ErrInvalidGrade
	}
}

var kilda06ErrInvalidGrade = fmt.Errorf("invalid evidence grade")

// KILDA06ValidateGrade checks that the provided grade is a valid, non‑generic
// public value.
func KILDA06ValidateGrade(g KILDA06LabelEvidenceGrade) error {
	switch g {
	case KILDA06EvidenceGradeGenericConfidence:
		return kilda06ErrInvalidGrade
	case KILDA06EvidenceGradeMathReference,
		KILDA06EvidenceGradeMeasuredOutcome,
		KILDA06EvidenceGradeHumanEvidence,
		KILDA06EvidenceGradeModelProposal,
		KILDA06EvidenceGradeUnknown:
		return nil
	default:
		return kilda06ErrInvalidGrade
	}
}

// kilda06Normalize trims spaces and converts the string to lower case.
func kilda06Normalize(s string) string {
	return strings.TrimSpace(strings.ToLower(s))
}
