package ktb

import "testing"

func TestValidCatalog(t *testing.T) {
	if err := ValidateCatalog(InvariantCatalog()); err != nil {
		t.Fatalf("catalog should be valid, got error: %v", err)
	}
}

func TestDuplicateID(t *testing.T) {
	dup := []KILInvariant{
		{ID: "DUP", Target: "A", Fixture: struct{}{}, Error: "E", RejectReason: "R"},
		{ID: "DUP", Target: "B", Fixture: struct{}{}, Error: "E2", RejectReason: "R2"},
	}
	if err := ValidateCatalog(dup); err == nil {
		t.Fatal("expected error for duplicate ID, got none")
	}
}

func TestMissingField(t *testing.T) {
	miss := []KILInvariant{
		{ID: "MISSING", Target: "X", Fixture: struct{}{}, Error: "", RejectReason: "R"},
	}
	if err := ValidateCatalog(miss); err == nil {
		t.Fatal("expected error for missing error field, got none")
	}
}
