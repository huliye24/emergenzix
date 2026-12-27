package historical

import (
	"testing"
)

// TestParseEvidenceGrade checks that known strings map to the expected
// constants and that unknown or reserved values trigger errors.
func TestKILDA06ParseEvidenceGrade(t *testing.T) {
	tests := []struct {
		in       string
		expected KILDA06LabelEvidenceGrade
		ok       bool // whether parsing should succeed
	}{
		{"math_reference", KILDA06EvidenceGradeMathReference, true},
		{"MEASURED_OUTCOME", KILDA06EvidenceGradeMeasuredOutcome, true},
		{"Human_Evidence", KILDA06EvidenceGradeHumanEvidence, true},
		{"model_proposal", KILDA06EvidenceGradeModelProposal, true},
		{"unknown", KILDA06EvidenceGradeUnknown, true},
		{"generic_confidence", "", false},
		{"not_a_grade", "", false},
	}

	for _, tt := range tests {
		got, err := KILDA06ParseEvidenceGrade(tt.in)
		if tt.ok {
			if err != nil {
				t.Fatalf("KILDA06ParseEvidenceGrade(%q) unexpected error: %v", tt.in, err)
			}
			if got != tt.expected {
				t.Fatalf("KILDA06ParseEvidenceGrade(%q) got %v, want %v", tt.in, got, tt.expected)
			}
		} else {
			if err == nil {
				t.Fatalf("KILDA06ParseEvidenceGrade(%q) expected error, got %v", tt.in, got)
			}
		}
	}
}

// TestValidateGrade ensures that only the public constants are
// considered valid. GenericConfidence and unknown values produce an error.
func TestKILDA06ValidateGrade(t *testing.T) {
	valid := []KILDA06LabelEvidenceGrade{
		KILDA06EvidenceGradeMathReference,
		KILDA06EvidenceGradeMeasuredOutcome,
		KILDA06EvidenceGradeHumanEvidence,
		KILDA06EvidenceGradeModelProposal,
		KILDA06EvidenceGradeUnknown,
	}

	for _, g := range valid {
		if err := KILDA06ValidateGrade(g); err != nil {
			t.Fatalf("KILDA06ValidateGrade(%v) unexpected error: %v", g, err)
		}
	}

	invalid := []KILDA06LabelEvidenceGrade{
		KILDA06EvidenceGradeGenericConfidence,
		"invalid_grade",
	}

	for _, g := range invalid {
		if err := KILDA06ValidateGrade(g); err == nil {
			t.Fatalf("KILDA06ValidateGrade(%v) expected error, got nil", g)
		}
	}
}
