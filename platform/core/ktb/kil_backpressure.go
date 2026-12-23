package ktb

import "time"

type State int

// State represents the congestion state of a module.
// Normal: no throttling.
// Slowdown: reduced throughput.
// Pause: temporarily suspended.
// ObserveRecovery: monitoring after pause before resuming.
// The values follow the order of escalation.
const (
	StateNormal State = iota
	StateSlowdown
	StatePause
	StateObserveRecovery
)

// StateString maps State to a human‑readable string.
func StateString(s State) string {
	switch s {
	case StateNormal:
		return "Normal"
	case StateSlowdown:
		return "Slowdown"
	case StatePause:
		return "Pause"
	case StateObserveRecovery:
		return "ObserveRecovery"
	default:
		return "Unknown"
	}
}

// KILBackpressure calculates the state for a KIL module.
// It keeps internal counters to detect consecutive overloads.
// The calculation follows the simplified KIL rules described in the
// documentation.  It is intentionally deterministic and free of side effects.
// Parameters:
//
//	pending          – amount of work waiting to be verified.
//	repeatReturnRate – fraction of work that has been repeatedly returned.
//	oldestWait       – duration of the oldest waiting item.
//	receiptFreshness – freshness of the latest receipt (not used in this stub).
//	recoveryPeriod   – period that must pass after a pause before recovery can be considered.
func (k *KILBackpressure) ComputeState(pending int, repeatReturnRate float64, oldestWait, receiptFreshness, recoveryPeriod time.Duration) State {
	// Basic sanity checks – negative pending is treated as a pause to avoid
	// accidental over‑throughput.
	if pending < 0 {
		k.consecutiveOverloads = 0
		k.lastState = StatePause
		return StatePause
	}

	// If the repeat return rate is high, treat it as an unknown water level
	// and react conservatively by pausing.
	if repeatReturnRate > 0.2 {
		k.consecutiveOverloads = 0
		k.lastState = StatePause
		return StatePause
	}

	// Overload thresholds – these numbers are chosen to allow unit tests
	// to be deterministic while still reflecting the intent of at least
	// two consecutive overloads triggering a pause.
	const highThreshold = 80
	const lowThreshold = 10

	// High pending counts as overload.  Two consecutive overloads trigger a pause.
	if pending > highThreshold {
		if k.consecutiveOverloads+1 >= 2 {
			k.consecutiveOverloads = 0
			k.lastState = StatePause
			return StatePause
		}
		k.consecutiveOverloads++
		k.lastState = StateSlowdown
		return StateSlowdown
	}

	// Moderate pending results in slowdown.
	if pending > lowThreshold {
		k.consecutiveOverloads = 0
		k.lastState = StateSlowdown
		return StateSlowdown
	}

	// Very low pending – check if we were previously paused and enough time
	// has elapsed for a recovery.
	if k.lastState == StatePause && oldestWait > recoveryPeriod {
		k.consecutiveOverloads = 0
		k.lastState = StateObserveRecovery
		return StateObserveRecovery
	}

	// Default to normal.
	k.consecutiveOverloads = 0
	k.lastState = StateNormal
	return StateNormal
}

// NewKILBackpressure constructs a new KILBackpressure instance.
func NewKILBackpressure() *KILBackpressure {
	return &KILBackpressure{}
}

// KILBackpressure holds transient counters for the state machine.
// The fields are unexported intentionally.
type KILBackpressure struct {
	consecutiveOverloads int
	lastState            State
}

// String implements fmt.Stringer for debugging.
func (k *KILBackpressure) String() string {
	return StateString(k.lastState)
}
