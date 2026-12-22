package historical

import "time"

// MotifAblationPhase identifies the phase of an observation.
// +: 0 for Reinforcement, 1 for Validation.
type MotifAblationPhase int

const (
	MotifAblationPhaseReinforcement MotifAblationPhase = iota
	MotifAblationPhaseValidation
)

// MotifAblationDirection represents the direction side of a reinforcement or
// validation. Allowed values are ±1.
type MotifAblationDirection int

const (
	MotifAblationDirectionNegative MotifAblationDirection = -1
	MotifAblationDirectionPositive MotifAblationDirection = 1
)

// MotifAblationEvent represents a single observation event. Symbol must be "BTC"
// for the event to be considered.
type MotifAblationEvent struct {
	Arm    string // e.g. "B" or "C"
	Symbol string // e.g. "BTC"
	Dir    MotifAblationDirection
	Phase  MotifAblationPhase
	Moment time.Time
}

// MotifAblationEligibility returns true if the provided events contain a valid
// consecutive pair of Reinforcement events for either arm B or arm C with the
// rules described above. It operates purely on the input slice and does not
// modify state.
func MotifAblationEligibility(events []MotifAblationEvent) bool {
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
	sorted := make([]MotifAblationEvent, len(events))
	copy(sorted, events)
	// Simple insertion sort for small slice.
	for i := 1; i < len(sorted); i++ {
		j := i
		for j > 0 && sorted[j-1].Moment.After(sorted[j].Moment) {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
			j--
		}
	}

	// Helper to find prior validation.
	hasPriorValidation := func(idx int) bool {
		arm := sorted[idx].Arm
		dir := sorted[idx].Dir
		for i := idx - 1; i >= 0; i-- {
			e := sorted[i]
			if e.Arm == arm && e.Dir == dir && e.Phase == MotifAblationPhaseValidation {
				return true
			}
		}
		return false
	}

	// Examine consecutive pairs.
	for i := 0; i < len(sorted)-1; i++ {
		cur := sorted[i]
		nxt := sorted[i+1]
		if cur.Arm != nxt.Arm {
			continue
		}
		if cur.Phase != MotifAblationPhaseReinforcement || nxt.Phase != MotifAblationPhaseReinforcement {
			continue
		}
		if cur.Dir != nxt.Dir {
			continue
		}
		if nxt.Moment.Sub(cur.Moment) > 4*time.Hour {
			continue
		}
		if cur.Arm == "B" {
			return true
		}
		if cur.Arm == "C" {
			if hasPriorValidation(i) {
				return true
			}
		}
	}
	return false
}
