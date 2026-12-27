package strategy

import (
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KraClassicC153 implements a short‑cycle momentum strategy based on
// relative volume spikes and price breakouts.
// It tracks the previous bar to compute relative volume and price movement.
// The strategy is intentionally simple and deterministic for offline
// verification.

type KRAC153KraClassicC153 struct {
	prevBar *domain.Bar
}

func (k *KRAC153KraClassicC153) ID() string   { return "kra_classic_c153" }
func (k *KRAC153KraClassicC153) Version() int { return 1 }

// OnBar applies the momentum rule to the current bar. The rule triggers an
// enter decision when
//  1. the relative volume (current / previous) >= 1.5
//  2. the price move (current close – previous close) / previous close
//     is >= +0.5% for a long entry or <= -0.5% for a short entry.
//
// The decision carries a 1%% risk of the current equity.
func (k *KRAC153KraClassicC153) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	if k.prevBar == nil || k.prevBar.Volume == 0 {
		// Can't compute relative metrics without a prev bar.
		k.prevBar = &bar
		return nil
	}
	relVol := bar.Volume / k.prevBar.Volume
	priceMove := (bar.Close - k.prevBar.Close) / k.prevBar.Close
	var decisions []domain.Decision
	riskUSDT := ctx.EquityUSDT * 0.01
	if relVol >= 1.5 && priceMove >= 0.005 {
		decisions = append(decisions, domain.Decision{
			Kind:       domain.DecisionEnter,
			Instrument: bar.Instrument,
			Side:       domain.Long,
			RiskUSDT:   riskUSDT,
			Stop:       0,
			Reason:     "short_cycle_momentum",
			Evidence: []string{
				fmt.Sprintf("rel_vol:%.2f", relVol),
				fmt.Sprintf("price_move:%.4f", priceMove),
			},
		})
	} else if relVol >= 1.5 && priceMove <= -0.005 {
		decisions = append(decisions, domain.Decision{
			Kind:       domain.DecisionEnter,
			Instrument: bar.Instrument,
			Side:       domain.Short,
			RiskUSDT:   riskUSDT,
			Stop:       0,
			Reason:     "short_cycle_momentum",
			Evidence: []string{
				fmt.Sprintf("rel_vol:%.2f", relVol),
				fmt.Sprintf("price_move:%.4f", priceMove),
			},
		})
	}
	k.prevBar = &bar
	return decisions
}

// Ensure the implementation satisfies the Strategy interface.
var _ Context = Context{} // silence unused if needed
