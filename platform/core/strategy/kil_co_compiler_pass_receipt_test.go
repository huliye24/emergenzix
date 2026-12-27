package strategy

import (
	"testing"
)

// TestValidReceipt ensures that a correctly formed receipt passes validation.
func TestKILCO09ValidReceipt(t *testing.T) {
	mapping := kilco09FakeMapping([]uint64{1, 2, 3}, 10)
	rec, err := NewKILCO09Receipt("KILCO09-OPT", "1.0.0", "abc123", "def456", mapping, 5, 100)
	if err != nil {
		t.Fatalf("expected valid receipt, got error: %v", err)
	}
	if rec.AfterHash == "" {
		t.Fatalf("AfterHash should not be empty")
	}
	ledger := NewKILCO09Ledger()
	if err := ledger.RegisterReceipt(rec); err != nil {
		t.Fatalf("ledger rejected valid receipt: %v", err)
	}
	if ledger.passCounts["KILCO09-OPT"] != 1 {
		t.Fatalf("ledger did not record pass count")
	}
}

// TestMissingBeforeHash verifies that a receipt with an empty BeforeHash is invalid.
func TestKILCO09MissingBeforeHash(t *testing.T) {
	mapping := kilco09FakeMapping([]uint64{1, 2}, 10)
	if _, err := NewKILCO09Receipt("KILCO09-OPT", "1.0.0", "", "def456", mapping, 3, 200); err == nil {
		t.Fatalf("expected error for missing before hash")
	}
}

// TestDuplicateReceipt verifies that the ledger rejects a duplicate receipt.
func TestKILCO09DuplicateReceipt(t *testing.T) {
	mapping := kilco09FakeMapping([]uint64{10}, 5)
	rec, err := NewKILCO09Receipt("KILCO09-DUP", "2.1", "h1", "h2", mapping, 1, 10)
	if err != nil {
		t.Fatalf("unexpected error building receipt: %v", err)
	}
	ledger := NewKILCO09Ledger()
	if err := ledger.RegisterReceipt(rec); err != nil {
		t.Fatalf("ledger register failed: %v", err)
	}
	if err := ledger.RegisterReceipt(rec); err == nil {
		t.Fatalf("ledger accepted duplicate receipt")
	}
}

// TestNegativeCost ensures that negative cost values are rejected.
func TestKILCO09NegativeCost(t *testing.T) {
	mapping := kilco09FakeMapping([]uint64{1}, 0)
	if _, err := NewKILCO09Receipt("KILCO09-COST", "1.0", "x", "y", mapping, -1, 5); err == nil {
		t.Fatalf("expected error for negative cost")
	}
}

// TestZeroOutputRoot ensures that a zero output root is invalid.
func TestKILCO09ZeroOutputRoot(t *testing.T) {
	mapping := kilco09FakeMapping([]uint64{1}, 0)
	if _, err := NewKILCO09Receipt("KILCO09-ROOT", "1.0", "x", "y", mapping, 0, 0); err == nil {
		t.Fatalf("expected error for zero output root")
	}
}

// TestMappingEmpty ensures that an empty mapping is rejected.
func TestKILCO09MappingEmpty(t *testing.T) {
	if _, err := NewKILCO09Receipt("KILCO09-EMPTY", "1.0", "x", "y", map[uint64]uint64{}, 0, 1); err == nil {
		t.Fatalf("expected error for empty mapping")
	}
}

// TestNoOpReceipt verifies that a no‑op receipt (before==after) is allowed.
func TestKILCO09NoOpReceipt(t *testing.T) {
	mapping := kilco09FakeMapping([]uint64{4, 5}, 0)
	if _, err := NewKILCO09Receipt("KILCO09-IDENT", "1.0", "hash", "hash", mapping, 0, 50); err != nil {
		t.Fatalf("no‑op receipt invalid: %v", err)
	}
}

// EOF
