package core

import (
	"os"
	"testing"
	"time"
)

func TestLeaseAcquireConflictRenewRelease(t *testing.T) {
	store, err := NewLeaseStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 18, 1, 0, 0, 0, time.UTC)
	lease, err := store.Acquire("task-a", "owner-1", 30*time.Second, now)
	if err != nil {
		t.Fatal(err)
	}
	if lease.Owner != "owner-1" {
		t.Fatalf("unexpected lease: %+v", lease)
	}
	if _, err := store.Acquire("task-a", "owner-2", 30*time.Second, now); err == nil {
		t.Fatal("second owner must be rejected while lease is live")
	}
	renewed, err := store.Renew("task-a", "owner-1", 60*time.Second, now.Add(10*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if renewed.ExpiresAt == lease.ExpiresAt {
		t.Fatal("renew did not extend expiry")
	}
	if _, err := store.Renew("task-a", "owner-2", 60*time.Second, now.Add(10*time.Second)); err == nil {
		t.Fatal("wrong owner renew must fail")
	}
	if err := store.Release("task-a", "owner-2"); err == nil {
		t.Fatal("wrong owner release must fail")
	}
	if err := store.Release("task-a", "owner-1"); err != nil {
		t.Fatal(err)
	}
	if _, live, err := store.Status("task-a", now.Add(20*time.Second)); err != nil || live {
		t.Fatalf("released lease should not be live: live=%v err=%v", live, err)
	}
}

func TestLeaseExpiryTakeover(t *testing.T) {
	store, err := NewLeaseStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 18, 1, 0, 0, 0, time.UTC)
	if _, err := store.Acquire("task-b", "owner-1", 30*time.Second, now); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Acquire("task-b", "owner-2", 30*time.Second, now.Add(31*time.Second)); err != nil {
		t.Fatal("expired lease should be takeover-able")
	}
	if _, _, err := store.Status("task-b", now.Add(31*time.Second)); err != nil {
		t.Fatal(err)
	}
}

func TestLeaseCorruptFailsClosed(t *testing.T) {
	store, err := NewLeaseStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 18, 1, 0, 0, 0, time.UTC)
	if _, err := store.Acquire("task-c", "owner-1", 30*time.Second, now); err != nil {
		t.Fatal(err)
	}
	_, leasePath := store.paths("task-c")
	if err := osWriteFile(leasePath, "not-json"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Status("task-c", now); err == nil {
		t.Fatal("corrupt lease must fail closed")
	}
}

func osWriteFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}
