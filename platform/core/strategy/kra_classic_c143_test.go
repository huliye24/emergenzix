package strategy

import (
	"testing"
	"time"
)

func TestKRAC143KRAClassicC143FailureCooldown(t *testing.T) {
	// use a short cooldown to keep test fast
	kr := KRAC143NewKRAClassicC143(2, 10*time.Second)

	// initial state: not shut down
	if kr.IsShutdown(time.Now()) {
		t.Fatalf("unexpected shutdown before start")
	}

	// Simulate two failures – should not trigger shutdown yet
	now := time.Unix(0, 0) // epoch
	if kr.RecordFailure(now) {
		t.Fatalf("shutdown triggered after first failure")
	}
	if kr.RecordFailure(now.Add(1 * time.Second)) {
		t.Fatalf("shutdown triggered after second failure")
	}

	// Third failure triggers shutdown
	timeAfterThird := now.Add(2 * time.Second)
	if !kr.RecordFailure(timeAfterThird) {
		t.Fatalf("shutdown not triggered after third consecutive failure")
	}

	if !kr.IsShutdown(timeAfterThird.Add(1 * time.Second)) {
		t.Fatalf("strategy still not in shutdown after third failure")
	}

	// While in shutdown, another failure remains shutdown
	if kr.RecordFailure(timeAfterThird.Add(3 * time.Second)) {
		// Additional failures during shutdown still keep it in shutdown
	}

	// After cooldown period, should exit shutdown
	timeAfterCooldown := timeAfterThird.Add(11 * time.Second) // 10s cooldown + 1s
	if kr.IsShutdown(timeAfterCooldown) {
		t.Fatalf("strategy remained in shutdown after cooldown period")
	}

	// After cooldown, another failure should be treated as fresh cycle
	timeAfterCooldownPlus := timeAfterCooldown.Add(1 * time.Second)
	if kr.RecordFailure(timeAfterCooldownPlus) {
		t.Fatalf("shutdown triggered prematurely after cooldown reset")
	}
	// second failure in new cycle
	if kr.RecordFailure(timeAfterCooldownPlus.Add(1 * time.Second)) {
		t.Fatalf("shutdown triggered prematurely after second failure in new cycle")
	}
	// third failure in new cycle triggers shutdown again
	if !kr.RecordFailure(timeAfterCooldownPlus.Add(1 * time.Second)) {
		t.Fatalf("shutdown not triggered after third failure in new cycle")
	}
}

func TestKRAC143KRAClassicC143SuccessResets(t *testing.T) {
	kr := KRAC143NewKRAClassicC143(1, 5*time.Second)

	// One failure triggers shutdown
	if !kr.RecordFailure(time.Now()) {
		t.Fatalf("expected shutdown after first failure with threshold 1")
	}

	// Success during shutdown should reset failures and clear shutdown
	kr.RecordSuccess(time.Now().Add(2 * time.Second))
	if kr.IsShutdown(time.Now().Add(3 * time.Second)) {
		t.Fatalf("strategy remained in shutdown after a success reset")
	}

	if kr.CurrentFailureCount() != 0 {
		t.Fatalf("failure count not reset after success: %d", kr.CurrentFailureCount())
	}
}
