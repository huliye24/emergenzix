package strategy

import "testing"

func TestKILAP07TransactionCommit(t *testing.T) {
	pool := KILAP07NewKILPool(10)
	// initial pool empty
	tx := KILAP07NewTransaction(pool)
	if err := tx.Expand("evt1", KILAP07Card{ID: "c1", Weight: 3}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := tx.Expand("evt2", KILAP07Card{ID: "c2", Weight: 4}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := tx.Validate(); err != nil {
		t.Fatalf("validation failed: %v", err)
	}
	tx.Commit()
	if pool.TotalWeight() != 7 {
		t.Errorf("expected weight 7, got %.1f", pool.TotalWeight())
	}
	if _, ok := pool.cards["c1"]; !ok {
		t.Error("card c1 missing after commit")
	}
}

func TestKILAP07TransactionRollbackOnFailure(t *testing.T) {
	pool := KILAP07NewKILPool(5)
	tx := KILAP07NewTransaction(pool)
	if err := tx.Expand("evt1", KILAP07Card{ID: "c1", Weight: 3}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := tx.Expand("evt2", KILAP07Card{ID: "c2", Weight: 4}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// this should trigger capacity exceeded validation failure
	if err := tx.Validate(); err == nil {
		t.Fatalf("expected validation failure but passed")
	}
	tx.Rollback()
	if len(pool.cards) != 0 {
		t.Errorf("expected empty pool after rollback, got %d cards", len(pool.cards))
	}
}

func TestKILAP07DuplicateEventID(t *testing.T) {
	pool := KILAP07NewKILPool(10)
	tx := KILAP07NewTransaction(pool)
	if err := tx.Expand("evt1", KILAP07Card{ID: "c1", Weight: 1}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := tx.Expand("evt1", KILAP07Card{ID: "c2", Weight: 1}); err == nil {
		t.Fatalf("expected duplicate event error but none returned")
	}
}

func TestKILAP07ProposeDrop(t *testing.T) {
	pool := KILAP07NewKILPool(10)
	pool.cards["c1"] = KILAP07Card{ID: "c1", Weight: 2}
	pool.cards["c2"] = KILAP07Card{ID: "c2", Weight: 3}
	tx := KILAP07NewTransaction(pool)
	if err := tx.ProposeDrop("evt1", "c1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := tx.Validate(); err != nil {
		t.Fatalf("validation failed: %v", err)
	}
	tx.Commit()
	if len(pool.cards) != 1 || pool.cards["c1"] != (KILAP07Card{}) {
		t.Errorf("expected only c2 after drop, got %+v", pool.cards)
	}
}
