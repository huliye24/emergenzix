package historical

import "testing"

func TestKILDNEDN16_AssociationOnlyExample(t *testing.T) {
	ex := KILDNEDN16_AssociationOnlyExample()
	if ex.Label != "association-only" {
		t.Fatalf("expected association-only got %s", ex.Label)
	}
	if ex.ID != "KILDNEDN16-001" {
		t.Fatalf("unexpected ID %s", ex.ID)
	}
}

func TestKILDNEDN16_IdentifiableTrialExample(t *testing.T) {
	ex := KILDNEDN16_IdentifiableTrialExample()
	if ex.Label != "identifiable" {
		t.Fatalf("expected identifiable got %s", ex.Label)
	}
	if ex.ID != "KILDNEDN16-002" {
		t.Fatalf("unexpected ID %s", ex.ID)
	}
}

func TestKILDNEDN16_ColliderExample(t *testing.T) {
	ex := KILDNEDN16_ColliderExample()
	if ex.Label != "inconclusive" {
		t.Fatalf("expected inconclusive got %s", ex.Label)
	}
	if ex.ID != "KILDNEDN16-003" {
		t.Fatalf("unexpected ID %s", ex.ID)
	}
}

func TestKILDNEDN16_CompleteExample(t *testing.T) {
	exs := KILDNEDN16_CompleteExample()
	if len(exs) != 3 {
		t.Fatalf("expected 3 examples got %d", len(exs))
	}
}
