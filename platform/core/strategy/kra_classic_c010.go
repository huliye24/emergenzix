package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
)

// ClassicC010 implements the Value + Momentum dual‑factor strategy.
// The strategy is intentionally lightweight: it requires no external data
// beyond the bar itself. Momentum is defined as the percent change between
// the open and close. Volume must exceed a hard‑coded threshold to avoid
// signalling based on micro‑volume spikes.
//
// The strategy follows the naming convention used in the repository:
//   * Identifier: "C010"
//   * Version:    1
//
// These values are confirmed in the strategy registry and unit tests.

const (
	T900x322momentumThreshold = 0.01 // 1% price move
	T900x322volumeThreshold   = 1000.0
)

type T900x322ClassicC010 struct{}

func (s *T900x322ClassicC010) ID() string   { return "C010" }
func (s *T900x322ClassicC010) Version() int { return 1 }

func (s *T900x322ClassicC010) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	// Simple validation – if volume is below threshold, stay flat.
	if bar.Volume < T900x322volumeThreshold {
		return []domain.Decision{domain.Decision{Kind: domain.DecisionWait, Instrument: bar.Instrument, Side: domain.Flat}}
	}

	// Compute percentage change from open to close.
	if bar.Open == 0 {
		// Avoid division by zero – treat as no movement.
		return []domain.Decision{domain.Decision{Kind: domain.DecisionWait, Instrument: bar.Instrument, Side: domain.Flat}}
	}
	pct := (bar.Close - bar.Open) / bar.Open
	if math.Abs(pct) < T900x322momentumThreshold {
		return []domain.Decision{domain.Decision{Kind: domain.DecisionWait, Instrument: bar.Instrument, Side: domain.Flat}}
	}

	// Decide direction based on sign of momentum.
	side := domain.Long
	if pct < 0 {
		side = domain.Short
	}

	decision := domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: bar.Instrument,
		Side:       side,
		// RiskUSDT and Stop are left at zero – this is a pure hypothesis test.
	}
	return []domain.Decision{decision}
}
