package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
)

// KRAClassicC265 implements a rolling new‑high breakout detection strategy.
// It examines the most recent `Window` market bars and signals a long entry
// when the current bar’s high exceeds the maximum high of that window.
// The strategy operates deterministically, suitable for offline
// diagnostics and unit tests.
//
// The struct is intentionally self‑contained and has no external
// dependencies.

type KRAClassicC265 struct {
	Window int
}

// NewKRAClassicC265 creates a strategy with the specified look‑back window.
// If window is less than 1 the strategy defaults to 1.
func NewKRAClassicC265(window int) *KRAClassicC265 {
	if window < 1 {
		window = 1
	}
	return &KRAClassicC265{Window: window}
}

// NewHigh returns true if the provided `current` bar’s high is strictly
// greater than the maximum high of the last `Window` bars in `history`.
func (k *KRAClassicC265) NewHigh(current domain.Bar, history []domain.Bar) bool {
	limit := k.Window
	if len(history) < limit {
		limit = len(history)
	}
	// If there is no history, consider the current bar a new high.
	if limit == 0 {
		return true
	}
	maxHigh := math.Inf(-1) // negative infinity
	for i := len(history) - limit; i < len(history); i++ {
		if history[i].High > maxHigh {
			maxHigh = history[i].High
		}
	}
	return current.High > maxHigh
}

// Decision produces a deterministic domain.Decision instance. It returns a
// DecisionEnter with side Long when a new high is detected; otherwise a
// DecisionWait is returned.
func (k *KRAClassicC265) Decision(current domain.Bar, history []domain.Bar) domain.Decision {
	if k.NewHigh(current, history) {
		return domain.Decision{Kind: domain.DecisionEnter, Instrument: current.Instrument, Side: domain.Long, RiskUSDT: 1000}
	}
	return domain.Decision{Kind: domain.DecisionWait, Instrument: current.Instrument, Side: domain.Flat}
}
