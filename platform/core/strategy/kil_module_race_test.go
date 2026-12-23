package strategy

import (
	"testing"
	"time"
)

func TestModuleRace(t *testing.T) {
	mr := NewModuleRace()
	// For stale takeover tests use shorter lease.
	mr.LeaseDuration = time.Duration(500 * time.Microsecond)
	const module = "module1"
	const worker1 = "improver"
	const worker2 = "verifier"

	// Acquire by worker1
	if err := mr.Acquire(worker1, module); err != nil {
		t.Fatalf("first acquire failed: %v", err)
	}

	// Overlapping acquire by worker2 should fail
	if err := mr.Acquire(worker2, module); err != ErrBusy {
		t.Fatalf("expected ErrBusy, got %v", err)
	}

	// Release by worker1
	if err := mr.Release(worker1, module); err != nil {
		t.Fatalf("release failed: %v", err)
	}

	// Now worker2 can acquire
	if err := mr.Acquire(worker2, module); err != nil {
		t.Fatalf("second acquire failed after release: %v", err)
	}
	// Release for cleanup
	mr.Release(worker2, module)

	// Stale takeover: worker1 acquires, wait for staleness, worker2 takes over
	if err := mr.Acquire(worker1, module); err != nil {
		t.Fatalf("stale acquire1 failed: %v", err)
	}
	// Wait beyond lease duration
	time.Sleep(2 * time.Millisecond) // 2ms > 0.5ms

	if err := mr.Acquire(worker2, module); err != nil {
		t.Fatalf("stale takeover failed: %v", err)
	}
	// Release for cleanup
	mr.Release(worker2, module)

	// Self-approval attempt: same worker claims again should error
	if err := mr.Acquire(worker1, module); err != nil {
		t.Fatalf("self acquire initial failed: %v", err)
	}
	if err := mr.Acquire(worker1, module); err != ErrSelf {
		t.Fatalf("expected ErrSelf on re-acquire, got %v", err)
	}
	mr.Release(worker1, module)
}
