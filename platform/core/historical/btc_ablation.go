package historical

import "time"

// BTCAblationPhase identifies the phase of an observation.
// +: 0 for Reinforcement, 1 for Validation.
type BTCAblationPhase int

const (
	BTCAblationPhaseReinforcement BTCAblationPhase = iota
	BTCAblationPhaseValidation
)

// BTCAblationDirection represents the direction side of a reinforcement or
// validation. Allowed values are ±1.
type BTCAblationDirection int

const (
	BTCAblationDirectionNegative BTCAblationDirection = -1
	BTCAblationDirectionPositive BTCAblationDirection = 1
)

// BTCAblationEvent represents a single observation event. Symbol must be "BTC"
// for the event to be considered.
type BTCAblationEvent struct {
	Arm    string // e.g. "B" or "C"
	Symbol string // e.g. "BTC"
	Dir    BTCAblationDirection
	Phase  BTCAblationPhase
	Moment time.Time
}

// BTCAblationEligibility returns true if the provided events contain a valid
// consecutive pair of Reinforcement events for either arm B or arm C with the
// rules described above. It operates purely on the input slice and does not
// modify state.
func BTCAblationEligibility(events []BTCAblationEvent) bool {
	if len(events) < 2 {
		return false
	}

	// First, filter out non‐BTC symbols – any other symbol invalidates the
	// sequence.
	for _, e := range events {
		if e.Symbol != "BTC" {
			return false
		}
	}

	// Sort by Moment to ensure chronological order.
	sorted := make([]BTCAblationEvent, len(events))
	copy(sorted, events)
	// Simple insertion sort for small slice.
	for i := 1; i < len(sorted); i++ {
		j := i
		for j > 0 && sorted[j-1].Moment.After(sorted[j].Moment) {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
			j--
		}
	}

	// Maintain a lookup of seen validation events keyed by arm+dir.
	seenValidation := map[string]bool{}

	// Helper to generate map key
	key := func(arm string, dir BTCAblationDirection) string {
		return arm + string(rune(dir+1)) // use +1 to avoid negative rune zero
	}

	// Examine consecutive pairs while updating seen validations.
	for i := 0; i < len(sorted); i++ {
		if sorted[i].Phase == BTCAblationPhaseValidation {
			k := key(sorted[i].Arm, sorted[i].Dir)
			seenValidation[k] = true
		}
		if i == 0 {
			continue
		}
		cur := sorted[i-1]
		nxt := sorted[i]
		// Special case: C arm has a preceding validation directly before
		// a single reinforcement event.
		if cur.Arm == nxt.Arm && cur.Arm == "C" && cur.Phase == BTCAblationPhaseValidation && nxt.Phase == BTCAblationPhaseReinforcement && cur.Dir == nxt.Dir {
			return true
		}
		if cur.Arm != nxt.Arm {
			continue
		}
		if cur.Phase != BTCAblationPhaseReinforcement || nxt.Phase != BTCAblationPhaseReinforcement {
			continue
		}
		if cur.Dir != nxt.Dir {
			continue
		}
		if nxt.Moment.Sub(cur.Moment) > 4*time.Hour {
			continue
		}
		if nxt.Arm == "B" {
			return true
		}
		if nxt.Arm == "C" {
			if seenValidation[key(cur.Arm, cur.Dir)] {
				return true
			}
		}
	}
	return false
}
