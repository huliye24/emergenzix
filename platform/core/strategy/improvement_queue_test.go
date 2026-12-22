package strategy

import (
	"testing"
	"time"
)

func TestKILQueueBasic(t *testing.T) {
	now := time.Now
	q := NewKILQueue(now, 5*time.Second)

	// role A acquires task X
	if !q.Acquire("A", "X") {
		t.Fatalf("role A should acquire task X")
	}
	// role B attempts same task X, should fail
	if q.Acquire("B", "X") {
		t.Fatalf("role B should not acquire already owned task X")
	}
	// role B acquires different task Y
	if !q.Acquire("B", "Y") {
		t.Fatalf("role B should acquire task Y")
	}
	// role A releases X
	if !q.Release("A") {
		t.Fatalf("role A should release task X")
	}
	// after release, role B can acquire X
	if !q.Acquire("B", "X") {
		t.Fatalf("role B should acquire task X after release")
	}
}

func TestKILQueueExpiry(t *testing.T) {
	// use a controllable clock
	start := time.Now()
	now := func() time.Time { return start }
	q := NewKILQueue(now, 1*time.Second)

	if !q.Acquire("A", "E1") {
		t.Fatalf("role A should acquire E1")
	}
	if q.IsExpired("E1") {
		t.Fatalf("task should not be expired immediately")
	}
	// fast forward time by 2s
	start = start.Add(2 * time.Second)
	if !q.IsExpired("E1") {
		t.Fatalf("task should be expired after 2s")
	}
}
