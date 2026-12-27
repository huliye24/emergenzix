package historical

import "testing"

func TestKILDNEDN15ValidProof(t *testing.T) {
	KILDNEDN15ClearPremises()
	// Setup premises
	KILDNEDN15AddPremise(KILDNEDN15Premise{Expr: "A"})
	KILDNEDN15AddPremise(KILDNEDN15Premise{Expr: "B"})

	steps := []KILDNEDN15Step{
		{Claim: KILDNEDN15Claim{Expr: "A"}, Premises: []KILDNEDN15Premise{{Expr: "A"}}},
		{Claim: KILDNEDN15Claim{Expr: "B"}, Premises: []KILDNEDN15Premise{{Expr: "B"}}},
		{Claim: KILDNEDN15Claim{Expr: "A"}, Premises: []KILDNEDN15Premise{{Expr: "A"}}},
	}
	ok, msg := KILDNEDN15VerifyProof(steps)
	if !ok {
		t.Fatalf("expected proof to be valid, got error: %s", msg)
	}
}

func TestKILDNEDN15InvalidProof(t *testing.T) {
	KILDNEDN15ClearPremises()
	KILDNEDN15AddPremise(KILDNEDN15Premise{Expr: "A"})

	steps := []KILDNEDN15Step{
		{Claim: KILDNEDN15Claim{Expr: "A"}, Premises: []KILDNEDN15Premise{{Expr: "A"}}},
		{Claim: KILDNEDN15Claim{Expr: "C"}, Premises: []KILDNEDN15Premise{{Expr: "A"}}},
	}
	ok, msg := KILDNEDN15VerifyProof(steps)
	if ok {
		t.Fatalf("expected proof to be invalid")
	}
	if msg == "" {
		t.Fatalf("expected error message for invalid step")
	}
}
