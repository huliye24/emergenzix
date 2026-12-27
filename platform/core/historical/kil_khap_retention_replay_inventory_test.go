package historical

import "testing"

func TestKILKHAPKH02DetermineEligibility(t *testing.T) {
	tests := []struct {
		name         string
		policy       KILKHAPKH02Policy
		wantEligible bool
		wantMissing  []string
	}{
		{
			name: "valid policy",
			policy: KILKHAPKH02Policy{
				RetentionHorizon: 30,
				SourcePermissions: map[string]bool{
					"dep1": true,
					"dep2": true,
				},
				LegalHoldFlag: false,
				DependencyIDs: []string{"dep1", "dep2"},
			},
			wantEligible: true,
		},
		{
			name: "missing dependency",
			policy: KILKHAPKH02Policy{
				RetentionHorizon: 10,
				SourcePermissions: map[string]bool{
					"dep1": true,
				},
				LegalHoldFlag: false,
				DependencyIDs: []string{"dep1", "dep2"},
			},
			wantEligible: false,
			wantMissing:  []string{"dep2"},
		},
		{
			name: "empty dependency id",
			policy: KILKHAPKH02Policy{
				RetentionHorizon:  5,
				SourcePermissions: nil,
				LegalHoldFlag:     false,
				DependencyIDs:     []string{""},
			},
			wantEligible: false,
			wantMissing:  []string{"<empty-id>"},
		},
		{
			name: "invalid horizon",
			policy: KILKHAPKH02Policy{
				RetentionHorizon:  0,
				SourcePermissions: nil,
				LegalHoldFlag:     false,
				DependencyIDs:     []string{"dep"},
			},
			wantEligible: false,
			wantMissing:  []string{"<invalid-horizon>"},
		},
		{
			name: "legal hold true no missing",
			policy: KILKHAPKH02Policy{
				RetentionHorizon:  1,
				SourcePermissions: nil,
				LegalHoldFlag:     true,
				DependencyIDs:     []string{},
			},
			wantEligible: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			eligible, missing := KILKHAPKH02DetermineEligibility(tt.policy)
			if eligible != tt.wantEligible {
				t.Fatalf("expected eligibility %v, got %v", tt.wantEligible, eligible)
			}
			if len(missing) != len(tt.wantMissing) {
				t.Fatalf("expected missing %v, got %v", tt.wantMissing, missing)
			}
			for i, exp := range tt.wantMissing {
				if missing[i] != exp {
					t.Fatalf("missing slice mismatch at %d: expected %s got %s", i, exp, missing[i])
				}
			}
		})
	}
}
