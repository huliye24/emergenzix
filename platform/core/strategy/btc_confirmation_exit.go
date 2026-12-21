package strategy

// This file implements standalone helper functions for confirming exit
// conditions in a trading strategy. The helpers are pure, do not depend
// on any external state, and operate on the domain.Bar type from the
// platform core. They are used in unit tests to validate various exit
// scenarios such as flow imbalance, volume median, phase-related
// conditions, hard‑protection rules, and post‑fill bar caps.

import (
	"sort"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// FlowCondition evaluates whether the taker share of the most recent bar
// is strictly above or strictly below 5000 basis points. The taker share is
// calculated as the ratio of TakerBuyQuote to QuoteVolume. 50% of quote
// volume corresponds to 5000 basis points. The function returns true if
// the share is not exactly 50%.
func FlowCondition(b domain.Bar) bool {
	if b.QuoteVolume == 0 {
		return false
	}
	share := b.TakerBuyQuote / b.QuoteVolume
	// 0.5 corresponds to 5000 bp. Strictly above or below means share != 0.5.
	return share != 0.5
}

// medianFloat returns the median of a slice of float64. If len(slice)%2==1
// returns the middle element; otherwise returns the lower of the two middle
// elements to keep deterministic output.
func medianFloat(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	sorted := make([]float64, len(vals))
	copy(sorted, vals)
	sort.Float64s(sorted)
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[mid]
	}
	return sorted[mid-1]
}

// VolumeCondition returns true if the most recent bar's volume is
// strictly greater than the median of the previous 20 completed bars. If
// fewer than 20 prior bars are available, it returns false.
func VolumeCondition(prevBars []domain.Bar) bool {
	// Expects prevBars to contain the bars *before* the current bar.
	if len(prevBars) < 21 {
		return false
	}
	vol := prevBars[len(prevBars)-1].Volume
	// take previous 20 volumes excluding the current bar
	prices := make([]float64, 0, 20)
	for i := len(prevBars) - 21; i < len(prevBars)-1; i++ {
		prices = append(prices, prevBars[i].Volume)
	}
	median := medianFloat(prices)
	return vol > median
}

// CombinedCondition returns true only if both the flow and volume conditions
// are satisfied for the latest bar. It requires the slice of bars that
// includes the latest bar as the last element.
func CombinedCondition(bars []domain.Bar) bool {
	if len(bars) < 1 {
		return false
	}
	latest := bars[len(bars)-1]
	// For volume condition we need the preceding 20 bars.
	if len(bars) < 21 {
		return false
	}
	return FlowCondition(latest) && VolumeCondition(bars)
}

// PhaseCondition returns true if the supplied phase indicates the strategy
// should exit for fragile or divergence phases.
func PhaseCondition(phase domain.ConsensusPhase) bool {
	switch phase {
	case domain.PhaseFragile, domain.PhaseDivergence:
		return true
	default:
		return false
	}
}

// HoldCapCondition returns true if the number of post‑fill bars falls within
// the inclusive range 1..6. The hit counts any full bars completed after
// the last fill.
func HoldCapCondition(cap int) bool {
	return cap >= 1 && cap <= 6
}

// HardProtection returns true unconditionally; when enabled it overrides all
// other conditions.
func HardProtection() bool {
	return true
}

// ShouldExit evaluates all exit conditions based on the supplied inputs and
// returns true if any exit condition dictates leaving the position. Hard
// protection overrides all other conditions.
func ShouldExit(phase domain.ConsensusPhase, bars []domain.Bar, cap int, hard bool) bool {
	if hard {
		return true
	}
	if PhaseCondition(phase) {
		return true
	}
	if HoldCapCondition(cap) {
		return true
	}
	if CombinedCondition(bars) {
		return true
	}
	return false
}
