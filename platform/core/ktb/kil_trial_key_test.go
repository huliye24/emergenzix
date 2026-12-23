package ktb

import (
	"testing"
)

func TestKILTrialKey_MultipleRuns(t *testing.T) {
	k1, err := NewKILTrialKey("run123", "fixtureA", "-O2", 4, 42, "case1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	k2, err := NewKILTrialKey("run123", "fixtureA", "-O2", 4, 42, "case1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	key1, _ := k1.Key()
	key2, _ := k2.Key()
	if key1 != key2 {
		t.Fatalf("keys differ for identical runs: %s vs %s", key1, key2)
	}

	// Different RunID should produce different key
	k3, _ := NewKILTrialKey("run456", "fixtureA", "-O2", 4, 42, "case1")
	key3, _ := k3.Key()
	if key1 == key3 {
		t.Fatalf("different RunID should yield different keys: %s vs %s", key1, key3)
	}

	// Missing required field should error
	_, err = NewKILTrialKey("", "fixtureA", "-O2", 4, 42, "case1")
	if err == nil {
		t.Fatalf("expected error for missing RunID, got nil")
	}

	// Should error for missing CompileArgs
	_, err = NewKILTrialKey("run", "fixtureA", "", 4, 42, "case1")
	if err == nil {
		t.Fatalf("expected error for missing CompileArgs, got nil")
	}

	// Should error for missing Concurrency
	_, err = NewKILTrialKey("run", "fixtureA", "-O2", 0, 42, "case1")
	if err == nil {
		t.Fatalf("expected error for missing Concurrency, got nil")
	}

	// Should error for missing TestCase
	_, err = NewKILTrialKey("run", "fixtureA", "-O2", 4, 42, "")
	if err == nil {
		t.Fatalf("expected error for missing TestCase, got nil")
	}
}
