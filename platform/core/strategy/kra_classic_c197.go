package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KraClassicC197 implements a micro momentum decay strategy. It tracks
// recent price changes and emits an exit decision when the momentum
// (price slope) starts to decrease.

// KraClassicC197 holds the minimal state required to evaluate momentum decay.
// The zero value is ready for use.

type KraClassicC197 struct {
	lastClose float64
	lastSlope float64
}

// NewKraClassicC197 creates a new strategy instance.
func NewKraClassicC197() *KraClassicC197 {
	return &KraClassicC197{}
}

// ID returns the strategy identifier.
func (k *KraClassicC197) ID() string { return "kra-classic-c197" }

// Version returns the strategy version.
func (k *KraClassicC197) Version() int { return 1 }

// OnBar updates the strategy state with a new bar and returns any decisions
// that the strategy generates.
func (k *KraClassicC197) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	// No decisions until we have at least one previous close to compute a slope.
	if k.lastClose == 0 {
		k.lastClose = bar.Close
		return nil
	}

	// Compute current price slope.
	slope := bar.Close - k.lastClose

	// Emit an exit decision when the current slope is positive but drops below
	// the previous slope. A previous slope of zero indicates no prior activity.
	if k.lastSlope != 0 && slope > 0 && slope < k.lastSlope {
		return []domain.Decision{{Kind: domain.DecisionExit, Instrument: ctx.Instrument}}
	}

	// Update state for next bar.
	k.lastSlope = slope
	k.lastClose = bar.Close
	return nil
}
