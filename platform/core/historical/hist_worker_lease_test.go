package historical

import "testing"

func TestAcquireSuccess(t *testing.T) {
	h := NewHistWorkerLease()
	id, attempt, err := h.Acquire("worker1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id == "" || attempt != 1 {
		t.Fatalf("invalid id or attempt: %s %d", id, attempt)
	}
	if h.Status() != LeaseStatusActive {
		t.Fatalf("status not active")
	}
}

func TestDuplicateAcquire(t *testing.T) {
	h := NewHistWorkerLease()
	if _, _, err := h.Acquire("worker1"); err != nil {
		t.Fatalf("err")
	}
	if _, _, err := h.Acquire("worker2"); err == nil {
		t.Fatalf("expected error for duplicate")
	}
}

func TestReleaseAndAcquireNew(t *testing.T) {
	h := NewHistWorkerLease()
	id1, _, _ := h.Acquire("worker1")
	if err := h.Release(id1); err != nil {
		t.Fatalf("release err")
	}
	id2, _, err := h.Acquire("worker2")
	if err != nil {
		t.Fatalf("new acquire err")
	}
	if id2 == id1 {
		t.Fatalf("should be new lease")
	}
}

func TestRenewSuccess(t *testing.T) {
	h := NewHistWorkerLease()
	id, _, _ := h.Acquire("worker1")
	if err := h.Renew(id); err != nil {
		t.Fatalf("renew err")
	}
	if h.Status() != LeaseStatusActive {
		t.Fatalf("status not active after renew")
	}
}

func TestRenewAfterRelease(t *testing.T) {
	h := NewHistWorkerLease()
	id, _, _ := h.Acquire("worker1")
	if err := h.Release(id); err != nil {
		t.Fatalf("release err")
	}
	if err := h.Renew(id); err == nil {
		t.Fatalf("expected error renewing released lease")
	}
}

func TestHeartbeatLostAcquisition(t *testing.T) {
	h := NewHistWorkerLease()
	id, _, _ := h.Acquire("worker1")
	if err := h.Renew(id); err != nil {
		t.Fatalf("renew err")
	}
	h.HeartbeatLost()
	if h.Status() != LeaseStatusUnknown {
		t.Fatalf("expected Unknown status")
	}
	_, _, err := h.Acquire("worker2")
	if err != nil {
		t.Fatalf("acquire after unknown err: %v", err)
	}
}

func TestAttemptCount(t *testing.T) {
	h := NewHistWorkerLease()
	if h.AttemptCount() != 0 {
		t.Fatalf("initial attempt count not 0")
	}
	_, _, _ = h.Acquire("a")
	if h.AttemptCount() != 1 {
		t.Fatalf("should be 1")
	}
	h.Release(h.LeaseID())
	_, _, _ = h.Acquire("b")
	if h.AttemptCount() != 2 {
		t.Fatalf("should be 2")
	}
}
