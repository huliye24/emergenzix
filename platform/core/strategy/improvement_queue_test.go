package strategy

import (
	"testing"
	"time"
)

func TestClaimAndRelease(t *testing.T) {
	q := NewQueue()
	t1 := &Task{ID: "t1", Module: "modA"}
	if err := q.Add(t1); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	// Improver claims the task
	if _, err := q.Claim("t1", "Improver", 1*time.Hour); err != nil {
		t.Fatalf("claim by Improver failed: %v", err)
	}

	// Verifier tries to claim same task – should fail
	if _, err := q.Claim("t1", "Verifier", 1*time.Hour); err == nil {
		t.Fatalf("Verifier should not claim already claimed task")
	}

	// Simulate lease expiry by resetting ClaimAt
	q.tasks["t1"].ClaimAt = time.Now().Add(-2 * time.Hour)

	// Now Verifier can claim
	if _, err := q.Claim("t1", "Verifier", 1*time.Hour); err != nil {
		t.Fatalf("Verifier should be able to claim after lease expires, got %v", err)
	}

	// Verify that Improver cannot claim again while Verifier holds it
	if _, err := q.Claim("t1", "Improver", 1*time.Hour); err == nil {
		t.Fatalf("Improver should not claim when Verifier holds the task")
	}

	// Release task by Verifier
	if err := q.Release("t1", "Verifier"); err != nil {
		t.Fatalf("Release failed: %v", err)
	}

	// Improver should now claim again
	if _, err := q.Claim("t1", "Improver", 1*time.Hour); err != nil {
		t.Fatalf("Improver should claim after release: %v", err)
	}
}

func TestSingleClaimPerAgent(t *testing.T) {
	q := NewQueue()
	t1 := &Task{ID: "t1", Module: "modA"}
	t2 := &Task{ID: "t2", Module: "modB"}
	if err := q.Add(t1); err != nil {
		t.Fatalf("Add t1 failed: %v", err)
	}
	if err := q.Add(t2); err != nil {
		t.Fatalf("Add t2 failed: %v", err)
	}

	// Improver claims first task
	if _, err := q.Claim("t1", "Improver", 1*time.Hour); err != nil {
		t.Fatalf("claim t1 failed: %v", err)
	}

	// Same agent tries to claim second task – should fail
	if _, err := q.Claim("t2", "Improver", 1*time.Hour); err == nil {
		t.Fatalf("Improver should not be able to claim second task")
	}
}
