package historical

import "testing"

func TestKILDNEDN06AdmitGrade(t *testing.T) {
	tests := []struct {
		name    string
		receipt KILDNEDN06Receipt
		allowed bool
		reason  string
	}{
		{
			name:    "S real allowed",
			receipt: KILDNEDN06Receipt{Grade: "S", Empirical: true, LockedSplit: false, Expired: false, Revoked: false, Availability: true},
			allowed: true,
		},
		{
			name:    "S real locked not allowed",
			receipt: KILDNEDN06Receipt{Grade: "S", Empirical: true, LockedSplit: true, Expired: false, Revoked: false, Availability: true},
			allowed: false,
		},
		{
			name:    "S real expired not allowed",
			receipt: KILDNEDN06Receipt{Grade: "S", Empirical: true, LockedSplit: false, Expired: true, Revoked: false, Availability: true},
			allowed: false,
		},
		{
			name:    "S fixture allowed",
			receipt: KILDNEDN06Receipt{Grade: "S", Empirical: false, LockedSplit: false, Expired: false, Revoked: false, Availability: true},
			allowed: true,
		},
		{
			name:    "S fixture locked not allowed",
			receipt: KILDNEDN06Receipt{Grade: "S", Empirical: false, LockedSplit: true, Expired: false, Revoked: false, Availability: true},
			allowed: false,
		},
		{
			name:    "A allowed",
			receipt: KILDNEDN06Receipt{Grade: "A", Empirical: false, LockedSplit: false, Expired: false, Revoked: false, Availability: true},
			allowed: true,
		},
		{
			name:    "A expired not allowed",
			receipt: KILDNEDN06Receipt{Grade: "A", Empirical: false, LockedSplit: false, Expired: true, Revoked: false, Availability: true},
			allowed: false,
		},
		{
			name:    "B denied",
			receipt: KILDNEDN06Receipt{Grade: "B", Empirical: false, LockedSplit: false, Expired: false, Revoked: false, Availability: true},
			allowed: false,
		},
		{
			name:    "C denied",
			receipt: KILDNEDN06Receipt{Grade: "C", Empirical: false, LockedSplit: false, Expired: false, Revoked: false, Availability: true},
			allowed: false,
		},
		{
			name:    "D denied",
			receipt: KILDNEDN06Receipt{Grade: "D", Empirical: false, LockedSplit: false, Expired: false, Revoked: false, Availability: true},
			allowed: false,
		},
		{
			name:    "Unknown grade denied",
			receipt: KILDNEDN06Receipt{Grade: "X", Empirical: false, LockedSplit: false, Expired: false, Revoked: false, Availability: true},
			allowed: false,
		},
		{
			name:    "Revoked denied",
			receipt: KILDNEDN06Receipt{Grade: "S", Empirical: true, LockedSplit: false, Expired: false, Revoked: true, Availability: true},
			allowed: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := KILDNEDN06AdmitGrade(tc.receipt)
			if got.Allowed != tc.allowed {
				t.Fatalf("expected allowed %v, got %v; reason %s", tc.allowed, got.Allowed, got.Reason)
			}
		})
	}
}
