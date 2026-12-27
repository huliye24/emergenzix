package historical

import "testing"

// TestClassifyAnswerability verifies that the classification logic follows spec.
func TestKILDNEDN20ClassifyAnswerability(t *testing.T) {
	tests := []struct {
		name     string
		evidence KILDNEDN20Evidence
		wantCat  KILDNEDN20AnswerabilityCategory
	}{
		{"none", KILDNEDN20Evidence{}, KILDNEDN20UNKNOWN},
		{"conflict", KILDNEDN20Evidence{"conflict": "conflict evidence"}, KILDNEDN20ABSTAIN},
		{"missing capability", KILDNEDN20Evidence{"missing_capability": "foo"}, KILDNEDN20REQUEST_EVIDENCE},
		{"clear answer", KILDNEDN20Evidence{"clear": "clear evidence"}, KILDNEDN20ANSWER},
		{"partial", KILDNEDN20Evidence{"partial": "partial evidence"}, KILDNEDN20QUALIFIED},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := KILDNEDN20ClassifyAnswerability(tc.evidence)
			if result.Category != tc.wantCat {
				t.Fatalf("expected category %v, got %v (rationale: %s)", tc.wantCat, result.Category, result.Rationale)
			}
		})
	}
}
