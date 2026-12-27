package historical

import "testing"

func TestKILDNEDN05GradeForEvidence(t *testing.T) {
	tests := []struct {
		name     string
		ev       KILDNEDN05Evidence
		expected KILDNEDN05Grade
	}{
		{
			name:     "S grade validated",
			ev:       KILDNEDN05Evidence{GradeOverride: "S", Validated: true, Provenance: "source", Leakage: false},
			expected: KILDNEDN05GradeS,
		},
		{
			name:     "A grade quality",
			ev:       KILDNEDN05Evidence{EvidenceQuality: "A", Provenance: "source"},
			expected: KILDNEDN05GradeA,
		},
		{
			name:     "B grade quality",
			ev:       KILDNEDN05Evidence{EvidenceQuality: "B"},
			expected: KILDNEDN05GradeB,
		},
		{
			name:     "C grade raw",
			ev:       KILDNEDN05Evidence{Provenance: "source"},
			expected: KILDNEDN05GradeC,
		},
		{
			name:     "D grade contaminated",
			ev:       KILDNEDN05Evidence{Contaminated: true},
			expected: KILDNEDN05GradeD,
		},
		{
			name:     "D grade duplicate override",
			ev:       KILDNEDN05Evidence{GradeOverride: "D", Duplicate: true},
			expected: KILDNEDN05GradeD,
		},
		{
			name:     "UNKNOWN override",
			ev:       KILDNEDN05Evidence{GradeOverride: "UNKNOWN"},
			expected: KILDNEDN05GradeUNKNOWN,
		},
		{
			name:     "HOLD override treated as UNKNOWN",
			ev:       KILDNEDN05Evidence{GradeOverride: "HOLD"},
			expected: KILDNEDN05GradeUNKNOWN,
		},
		{
			name:     "No provenance leads to D",
			ev:       KILDNEDN05Evidence{Provenance: ""},
			expected: KILDNEDN05GradeD,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := KILDNEDN05GradeForEvidence(tt.ev)
			if got != tt.expected {
				t.Fatalf("expected %s, got %s", tt.expected, got)
			}
		})
	}
}
