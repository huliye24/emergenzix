package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KraClassicC152 implements a simplified First Red Day diagnostic.
// It tracks consecutive days of price increase. When a downward move
// follows at least three consecutive up days, it emits a single DecisionEnter
// (short side) with a placeholder risk value.
// The strategy is stateful and retains its own internal counters across
// calls to OnBar.

type KRAC152KraClassicC152 struct {
	consecutive int
	lastClose   float64
}

func (k *KRAC152KraClassicC152) ID() string   { return "kra_classic_c152" }
func (k *KRAC152KraClassicC152) Version() int { return 1 }

// OnBar updates the internal state and emits a decision when the first red
// day condition is met.
func (k *KRAC152KraClassicC152) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	if k.lastClose == 0 {
		k.lastClose = bar.Close
		// Treat the first bar as the start of a streak.
		k.consecutive = 1
		return nil
	}
	var decisions []domain.Decision
	if bar.Close > k.lastClose {
		k.consecutive++
	} else if bar.Close < k.lastClose {
		// Downward move.
		if k.consecutive >= 3 {
			decisions = append(decisions, domain.Decision{
				Kind:       domain.DecisionEnter,
				Instrument: bar.Instrument,
				Side:       domain.Short,
				RiskUSDT:   1.0,
				Reason:     "First Red Day detected",
			})
			// Reset counter after the red day is fired.
			k.consecutive = 1
		} else {
			k.consecutive = 1
		}
	} else {
		// No price change – treat as continuation of current streak.
		k.consecutive++
	}
	k.lastClose = bar.Close
	return decisions
}
