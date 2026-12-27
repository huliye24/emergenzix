package strategy

import "time"

// KRAC313 implements the KRA Classic C313 offline strategy simulation.
// It follows a deterministic finite state machine defined in the
// specification: WAIT/OBSERVE → PROBE_SIM → (CONFIRMED_SIM | REJECT) → EXIT_SIM → REVIEW.
// The simulation is fully deterministic and does not depend on external
// services or stateful registries.

type KRAC313State string

const (
	KRAC313StateObserve KRAC313State = "WAIT/OBSERVE"
	KRAC313StateProbe   KRAC313State = "PROBE_SIM"
	KRAC313StateConfirm KRAC313State = "CONFIRMED_SIM"
	KRAC313StateReject  KRAC313State = "REJECT"
	KRAC313StateExit    KRAC313State = "EXIT_SIM"
	KRAC313StateReview  KRAC313State = "REVIEW"
)

// KRAC313Input defines the immutable snapshot of market data used for a single
// simulation run. Only a minimal subset of fields required for the
// deterministic state machine is included.
// Additional fields (such as volatility, depth, etc.) can be added in
// future without affecting the public API.

type KRAC313Input struct {
	Asset        string
	DecisionGrid []time.Time
	EventTime    time.Time
	Simulated    bool    // true if a simulated trade happened
	Spread       float64 // must be >0 to be considered a valid order
}

// KRAC313 represents an instance of the strategy. It does not maintain any
// internal state across runs.
// The name follows the KRAC313 prefix as required.

type KRAC313 struct{}

// NewKRAC313 creates a new strategy instance.
func NewKRAC313() *KRAC313 {
	return &KRAC313{}
}

// Run executes the lifecycle simulation for the supplied KRAC313Input. It returns
// the final state after the REVIEW step and a slice of audited events.
// The audit slice is ordered chronologically of state entries.
func (k *KRAC313) Run(inp KRAC313Input) (KRAC313State, []string) {
	audit := []string{"State: " + string(KRAC313StateObserve)}
	// Decision grid lookup
	inGrid := false
	for _, t := range inp.DecisionGrid {
		if t.Equal(inp.EventTime) || t.Before(inp.EventTime) {
			inGrid = true
			break
		}
	}
	if !inGrid {
		audit = append(audit, "State: "+string(KRAC313StateExit), "State: "+string(KRAC313StateReview))
		return KRAC313StateReview, audit
	}
	// Enter PROBE_SIM
	audit = append(audit, "State: "+string(KRAC313StateProbe))
	// Validate spread
	if inp.Spread <= 0 {
		audit = append(audit, "State: "+string(KRAC313StateReject), "State: "+string(KRAC313StateExit), "State: "+string(KRAC313StateReview))
		return KRAC313StateReview, audit
	}
	// Simulated trade result
	if inp.Simulated {
		audit = append(audit, "State: "+string(KRAC313StateConfirm))
	} else {
		audit = append(audit, "State: "+string(KRAC313StateReject))
	}
	audit = append(audit, "State: "+string(KRAC313StateExit), "State: "+string(KRAC313StateReview))
	return KRAC313StateReview, audit
}
