package strategy

import "testing"

func TestKILRL09TerminalRewardBinder_BindAndGet(t *testing.T) {
	binder := KILRL09NewTerminalRewardBinder()
	pool := "pool-1"
	receipt := KILRL09Receipt("resp-1234")

	if err := binder.Bind(pool, receipt); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	// Get should return same receipt
	got, err := binder.Get(pool)
	if err != nil {
		t.Fatalf("expected receipt, got error %v", err)
	}
	if got != receipt {
		t.Fatalf("expected receipt %s, got %s", receipt, got)
	}

	// Bind again with same id – idempotent, should succeed
	if err := binder.Bind(pool, receipt); err != nil {
		t.Fatalf("duplicate bind should be idempotent, got %v", err)
	}

	// Bind with different receipt – should error
	if err := binder.Bind(pool, KILRL09Receipt("resp-9999")); err == nil {
		t.Fatalf("expected conflict error on different receipt, got none")
	} else if !KILRL09IsConflictingReceipt(err) {
		t.Fatalf("expected conflict error, got %v", err)
	}
}

func TestKILRL09TerminalRewardBinder_UnknownAndMissing(t *testing.T) {
	binder := KILRL09NewTerminalRewardBinder()
	pool := "pool-unknown"

	// Missing receipt should error on get
	if _, err := binder.Get(pool); err == nil {
		t.Fatalf("expected missing receipt error, got none")
	} else if !KILRL09IsMissingReceipt(err) {
		t.Fatalf("expected missing receipt error, got %v", err)
	}

	// Bind with empty receipt should error
	if err := binder.Bind(pool, KILRL09Receipt("")); err == nil {
		t.Fatalf("expected unknown reward error on empty receipt, got none")
	} else if !KILRL09IsUnknownReward(err) {
		t.Fatalf("expected unknown reward error, got %v", err)
	}
}

//--- end of file
