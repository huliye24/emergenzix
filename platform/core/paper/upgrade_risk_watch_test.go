package paper

import "testing"

func TestRiskWatchFlags(t *testing.T) {
	tests := []struct {
		name   string
		flags  RiskWatch
		expect struct {
			newRisk bool
			recon   bool
			protect bool
		}
	}{
		{"all false", RiskWatch{}, struct{ newRisk, recon, protect bool }{true, true, true}},
		{"expired approval", RiskWatch{ExpiredApproval: true}, struct{ newRisk, recon, protect bool }{false, true, true}},
		{"disabled entry", RiskWatch{DisabledEntry: true}, struct{ newRisk, recon, protect bool }{false, true, true}},
		{"kill", RiskWatch{Kill: true}, struct{ newRisk, recon, protect bool }{false, true, true}},
		{"stale feed", RiskWatch{StaleFeed: true}, struct{ newRisk, recon, protect bool }{false, true, true}},
		{"model failure", RiskWatch{ModelFailure: true}, struct{ newRisk, recon, protect bool }{false, true, true}},
		{"multiple flags", RiskWatch{ExpiredApproval: true, DisabledEntry: true, Kill: true}, struct{ newRisk, recon, protect bool }{false, true, true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.flags.StatusReports()
			if got["newRiskAllowed"] != tt.expect.newRisk {
				t.Fatalf("expected newRiskAllowed %v, got %v", tt.expect.newRisk, got["newRiskAllowed"])
			}
			if got["reconciliationEnabled"] != tt.expect.recon {
				t.Fatalf("expected reconciliationEnabled %v, got %v", tt.expect.recon, got["reconciliationEnabled"])
			}
			if got["positionProtectEnabled"] != tt.expect.protect {
				t.Fatalf("expected positionProtectEnabled %v, got %v", tt.expect.protect, got["positionProtectEnabled"])
			}
		})
	}
}

func TestRecoveryFreshEvidence(t *testing.T) {
	rw := RiskWatch{ExpiredApproval: true}
	if rw.NewRiskAllowed() {
		t.Fatalf("expected NewRiskAllowed false when expired approval set")
	}
	// Simulate clearing the expired flag as fresh evidence arrives.
	rw.ExpiredApproval = false
	if !rw.NewRiskAllowed() {
		t.Fatalf("expected NewRiskAllowed true after clearing expired approval")
	}
}
