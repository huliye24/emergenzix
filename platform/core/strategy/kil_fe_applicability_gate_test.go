package strategy

import "testing"

func TestKILFE15KILFEApplicabilityGate_CheckApplicability(t *testing.T) {
	gate := KILFE15NewKILFEApplicabilityGate()

	// Register a factor with one supported profile hash.
	err := gate.KILFERegisterFactor("factorA", 1, "schemaABC", []string{"profileHash1"})
	if err != nil {
		t.Fatalf("unexpected error registering factor: %v", err)
	}

	// 1. Exact match – should be IN_SCOPE.
	if res, err := gate.KILFECheckApplicability("factorA", 1, "profileHash1"); err != nil || res != KILFE15KILFEResultInScope {
		t.Fatalf("expected IN_SCOPE, got %v, err %v", res, err)
	}

	// 2. Unsupported profile – OUT_OF_SCOPE.
	if res, err := gate.KILFECheckApplicability("factorA", 1, "unknownProfile"); err != nil || res != KILFE15KILFEResultOutOfScope {
		t.Fatalf("expected OUT_OF_SCOPE, got %v, err %v", res, err)
	}

	// 3. Version mismatch – OUT_OF_SCOPE.
	if res, err := gate.KILFECheckApplicability("factorA", 2, "profileHash1"); err != nil || res != KILFE15KILFEResultOutOfScope {
		t.Fatalf("expected OUT_OF_SCOPE for version mismatch, got %v, err %v", res, err)
	}

	// 4. Factor not registered – UNKNOWN.
	if res, err := gate.KILFECheckApplicability("unknownFactor", 1, "profileHash1"); err != nil || res != KILFE15KILFEResultUnknown {
		t.Fatalf("expected UNKNOWN for unknown factor, got %v, err %v", res, err)
	}
}

func TestKILFE15KILFEApplicabilityGate_RegistrationErrors(t *testing.T) {
	gate := KILFE15NewKILFEApplicabilityGate()

	// Empty factor id.
	if err := gate.KILFERegisterFactor("", 1, "sx", nil); err == nil {
		t.Errorf("expected error for empty factor id")
	}

	// Negative version.
	if err := gate.KILFERegisterFactor("fid", -5, "sx", nil); err == nil {
		t.Errorf("expected error for negative factor version")
	}

	// Successful registration.
	if err := gate.KILFERegisterFactor("fid", 1, "sx", nil); err != nil {
		t.Errorf("unexpected error registering factor fid: %v", err)
	}

	// Duplicate registration.
	if err := gate.KILFERegisterFactor("fid", 1, "sx", nil); err == nil {
		t.Errorf("expected error for duplicate factor registration")
	}
}
