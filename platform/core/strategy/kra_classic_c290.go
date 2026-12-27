package strategy

// KRAClassicC290 implements the “时段初期方向延续” KRA. It checks whether a short‑period
// candle's momentum (based on the first closed candle) persists over subsequent
// candles. Only complete bars are considered – the last candle must be closed.
//
// If the momentum continues, it returns a Decision to enter with the same
// direction; otherwise it returns nil.  No risk or size parameters are set –
// tests can supply them if desired.
//
// The function tolerates a single‑bar slice or an empty slice and yields no
// decision in those cases.
//
// The returned Decision uses a confidence of 1.0 and the reason “C290
// MomentumContinue”.

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KRAClassicC290 is a marker type.
type KRAClassicC290 struct{}

// Evaluate generates a Decision based on the continuity of momentum over
// the supplied bars.  Bars must be sorted by CloseTime ascending.
// instrument is the symbol to assign to the Decision.
func (k *KRAClassicC290) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if len(bars) < 2 {
		// Need at least two bars to assess momentum continuity.
		return nil
	}

	// Determine initial momentum direction from the first bar.
	firstBar := bars[0]
	initialDiff := firstBar.Close - firstBar.Open
	if initialDiff == 0 {
		return nil
	}
	momentumSign := sign(initialDiff)

	// Validate that subsequent bars maintain the same direction.
	for i := 1; i < len(bars); i++ {
		prevClose := bars[i-1].Close
		currClose := bars[i].Close
		diff := currClose - prevClose
		if diff == 0 {
			// Flat price change; treat as continuation.
			continue
		}
		if sign(diff)*momentumSign < 0 {
			// Direction reversed.
			return nil
		}
	}

	side := domain.Flat
	if momentumSign > 0 {
		side = domain.Long
	} else if momentumSign < 0 {
		side = domain.Short
	}
	if side == domain.Flat {
		return nil
	}
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       side,
		RiskUSDT:   0,
		Confidence: 1.0,
		Reason:     "C290 MomentumContinue",
	}
}

// sign returns 1 for positive, -1 for negative, 0 for zero.
func sign(v float64) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	default:
		return 0
	}
}
