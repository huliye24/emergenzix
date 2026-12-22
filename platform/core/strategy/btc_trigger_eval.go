package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// LeagueTrigger evaluates deterministic BTC entry triggers on closed bars.
// It is a pure predicate and never places orders.
type LeagueTriggerInput struct {
	Symbol     string
	Direction  domain.Side
	PriorPhase domain.ConsensusPhase
	Phase      domain.ConsensusPhase
	Bars       []domain.Bar
}

type LeagueTriggerKind string

const (
	LeagueTriggerStrength LeagueTriggerKind = "strength"
	LeagueTriggerRepair   LeagueTriggerKind = "repair"
	LeagueTriggerBreakout LeagueTriggerKind = "breakout"
	LeagueTriggerReclaim  LeagueTriggerKind = "reclaim"
)

// LeagueTrigger returns the first matching trigger kind and true, or false.
// Invalid symbol/direction, insufficient history and ties do not trigger.
// The order is strength, repair, breakout, reclaim.
func LeagueTrigger(in LeagueTriggerInput) (LeagueTriggerKind, bool) {
	if in.Symbol != "BTC" || (in.Direction != domain.Long && in.Direction != domain.Short) {
		return "", false
	}
	// Strength: enter REINFORCEMENT from a different prior phase.
	if in.PriorPhase != domain.PhaseReinforcement && in.Phase == domain.PhaseReinforcement {
		return LeagueTriggerStrength, true
	}
	// Repair: same-side DIVERGENCE to VALIDATION.
	if in.PriorPhase == domain.PhaseDivergence && in.Phase == domain.PhaseValidation {
		return LeagueTriggerRepair, true
	}
	if len(in.Bars) < 7 {
		return "", false
	}
	last := in.Bars[len(in.Bars)-1]
	prev := in.Bars[len(in.Bars)-2]
	high6 := in.Bars[len(in.Bars)-7].High
	low6 := in.Bars[len(in.Bars)-7].Low
	for _, bar := range in.Bars[len(in.Bars)-6 : len(in.Bars)-1] {
		if bar.High > high6 {
			high6 = bar.High
		}
		if bar.Low < low6 {
			low6 = bar.Low
		}
	}
	// Breakout must be strictly beyond the preceding six bars.
	if in.Direction == domain.Long && last.Close > high6 {
		return LeagueTriggerBreakout, true
	}
	if in.Direction == domain.Short && last.Close < low6 {
		return LeagueTriggerBreakout, true
	}
	// Reclaim compares previous and current close to the same frozen midpoint.
	mid := (high6 + low6) / 2
	if in.Direction == domain.Long && prev.Close < mid && last.Close > mid {
		return LeagueTriggerReclaim, true
	}
	if in.Direction == domain.Short && prev.Close > mid && last.Close < mid {
		return LeagueTriggerReclaim, true
	}
	return "", false
}
