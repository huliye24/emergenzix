package strategy

import (
	"testing"
	"time"
)

func TestSuccessfulApproval(t *testing.T) {
	start := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	fake := NewFakeClock(start)
	k := NewKSLOwnerRace(fake)

	// Add and verify approval.
	if err := k.AddApproval("alice", "dig1", time.Hour, "symbolA"); err != nil {
		t.Fatalf("unexpected error adding approval: %v", err)
	}
	if err := k.Verify("alice", "dig1", "symbolA"); err != nil {
		t.Fatalf("expected success, got: %v", err)
	}

	// After finalisation, adding new approval should fail.
	if err := k.AddApproval("bob", "dig2", time.Hour, "symbolB"); err == nil {
		t.Fatalf("expected error after finalised, got nil")
	}
}

func TestDuplicateOwner(t *testing.T) {
	fake := NewFakeClock(time.Now())
	k := NewKSLOwnerRace(fake)
	if err := k.AddApproval("alice", "dig1", time.Hour, "symbolA"); err != nil {
		t.Fatalf("unexpected add error: %v", err)
	}
	if err := k.AddApproval("alice", "dig1", time.Hour, "symbolA"); err == nil {
		t.Fatalf("expected duplicate error, got nil")
	}
}

func TestExpiredApproval(t *testing.T) {
	start := time.Now()
	fake := NewFakeClock(start)
	k := NewKSLOwnerRace(fake)
	if err := k.AddApproval("alice", "dig1", time.Minute, "symbolA"); err != nil {
		t.Fatalf("add error: %v", err)
	}
	fake.Advance(2 * time.Minute)
	if err := k.Verify("alice", "dig1", "symbolA"); err == nil {
		t.Fatalf("expected expired error, got nil")
	}
}

func TestRevokedApproval(t *testing.T) {
	fake := NewFakeClock(time.Now())
	k := NewKSLOwnerRace(fake)
	if err := k.AddApproval("alice", "dig1", time.Hour, "symbolA"); err != nil {
		t.Fatalf("add error: %v", err)
	}
	if err := k.Revoke("alice"); err != nil {
		t.Fatalf("revoke error: %v", err)
	}
	if err := k.Verify("alice", "dig1", "symbolA"); err == nil {
		t.Fatalf("expected revoked error, got nil")
	}
}

func TestDigestMismatch(t *testing.T) {
	fake := NewFakeClock(time.Now())
	k := NewKSLOwnerRace(fake)
	if err := k.AddApproval("alice", "dig1", time.Hour, "symbolA"); err != nil {
		t.Fatalf("add error: %v", err)
	}
	if err := k.Verify("alice", "dig2", "symbolA"); err == nil {
		t.Fatalf("expected digest mismatch error, got nil")
	}
}

func TestScopeMismatch(t *testing.T) {
	fake := NewFakeClock(time.Now())
	k := NewKSLOwnerRace(fake)
	if err := k.AddApproval("alice", "dig1", time.Hour, "symbolA"); err != nil {
		t.Fatalf("add error: %v", err)
	}
	if err := k.Verify("alice", "dig1", "symbolB"); err == nil {
		t.Fatalf("expected scope mismatch error, got nil")
	}
}

func TestWildcardOwner(t *testing.T) {
	fake := NewFakeClock(time.Now())
	k := NewKSLOwnerRace(fake)
	if err := k.AddApproval("*", "dig", time.Hour, "symbol"); err == nil {
		t.Fatalf("expected wildcard owner error, got nil")
	}
}
