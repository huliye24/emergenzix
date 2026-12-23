package ktb

import (
	"testing"
	"time"
)

func TestKILBackpressureStateTransitions(t *testing.T) {
	kb := NewKILBackpressure()

	// 1. Negative pending triggers pause
	if s := kb.ComputeState(-5, 0.0, time.Minute, time.Second, time.Hour); s != StatePause {
		t.Fatalf("expected pause for negative pending, got %s", StateString(s))
	}

	// 2. High repeat return rate triggers pause regardless of pending
	if s := kb.ComputeState(10, 0.3, time.Minute, time.Second, time.Hour); s != StatePause {
		t.Fatalf("expected pause for high repeat return rate, got %s", StateString(s))
	}

	// 3. One overload leads to slowdown
	if s := kb.ComputeState(90, 0.0, time.Minute, time.Second, time.Hour); s != StateSlowdown {
		t.Fatalf("expected slowdown on first overload, got %s", StateString(s))
	}

	// 4. Second consecutive overload triggers pause
	if s := kb.ComputeState(95, 0.0, time.Minute, time.Second, time.Hour); s != StatePause {
		t.Fatalf("expected pause on second consecutive overload, got %s", StateString(s))
	}

	// 5. After pause, low pending with insufficient idle time stays normal
	if s := kb.ComputeState(5, 0.0, time.Minute, time.Second, time.Hour); s != StateNormal {
		t.Fatalf("expected normal after pause with low pending, got %s", StateString(s))
	}

	// 6. After pause, low pending but oldestWait exceeds recovery period triggers ObserveRecovery
	kb = NewKILBackpressure()
	// force a pause first
	kb.ComputeState(90, 0.0, time.Minute, time.Second, time.Hour) // slowdown
	kb.ComputeState(95, 0.0, time.Minute, time.Second, time.Hour) // pause
	if s := kb.ComputeState(5, 0.0, 2*time.Hour, time.Second, time.Hour); s != StateObserveRecovery {
		t.Fatalf("expected observe recovery, got %s", StateString(s))
	}
}

func TestStateString(t *testing.T) {
	if StateString(StateNormal) != "Normal" {
		t.Errorf("StateString(StateNormal) expected \"Normal\"")
	}
	if StateString(StateSlowdown) != "Slowdown" {
		t.Errorf("StateString(StateSlowdown) expected \"Slowdown\"")
	}
	if StateString(StatePause) != "Pause" {
		t.Errorf("StateString(StatePause) expected \"Pause\"")
	}
	if StateString(StateObserveRecovery) != "ObserveRecovery" {
		t.Errorf("StateString(StateObserveRecovery) expected \"ObserveRecovery\"")
	}
}
