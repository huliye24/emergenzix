package ktb

import (
	"fmt"
	"testing"
)

func TestValidCatalog(t *testing.T) {
	if err := ValidateCatalog(InvariantCatalog()); err != nil {
		t.Fatalf("catalog should be valid, got error: %v", err)
	}
}

func TestDuplicateID(t *testing.T) {
	dup := []KILInvariant{{ID: "DUP", Target: "A", Fixture: struct{}{}, Error: "E", RejectReason: "R"},
		{ID: "DUP", Target: "B", Fixture: struct{}{}, Error: "E2", RejectReason: "R2"},
	}
	if err := ValidateCatalog(dup); err == nil {
		t.Fatal("expected error for duplicate ID, got none")
	}
}

func TestMissingField(t *testing.T) {
	miss := []KILInvariant{{ID: "MISSING", Target: "X", Fixture: struct{}{}, Error: "", RejectReason: "R"}}
	if err := ValidateCatalog(miss); err == nil {
		t.Fatal("expected error for missing error field, got none")
	}
}

// TestLargeScaleValidCatalog verifies that ValidateCatalog can handle many entries.
func TestLargeScaleValidCatalog(t *testing.T) {
	const n = 10000
	large := make([]KILInvariant, n)
	for i := 0; i < n; i++ {
		large[i] = KILInvariant{ID: fmt.Sprintf("ID%04d", i), Target: "Target", Fixture: struct{}{}, Error: "Err", RejectReason: "Reason"}
	}
	if err := ValidateCatalog(large); err != nil {
		t.Fatalf("unexpected error on large catalog: %v", err)
	}
}
