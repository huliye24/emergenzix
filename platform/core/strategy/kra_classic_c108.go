package strategy

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

type KRAC108KRAClassicC108 struct {
	DrawdownTrigger float64
	Mode            string // rapid / cooldown / stop
	CooldownBars    int
}

// Evaluate compares preregistered re-entry rules after a drawdown on the same
// frozen bar path. It returns an entry decision only when the selected rule
// permits it; mode "stop" never re-enters after the drawdown.
func (k *KRAC108KRAClassicC108) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if k == nil || len(bars) < 3 || k.DrawdownTrigger <= 0 || !KRAC108krC108Finite(k.DrawdownTrigger) || k.DrawdownTrigger > 1 {
		return nil
	}
	peak, peakIdx := bars[0].Close, 0
	if peak <= 0 || !KRAC108krC108Finite(peak) {
		return nil
	}
	for i, b := range bars {
		if b.Close <= 0 || !KRAC108krC108Finite(b.Close) {
			return nil
		}
		if b.Close > peak {
			peak, peakIdx = b.Close, i
		}
	}
	troughIdx := -1
	trough := math.Inf(1)
	for i := peakIdx + 1; i < len(bars); i++ {
		if bars[i].Close < trough {
			trough, troughIdx = bars[i].Close, i
		}
	}
	if troughIdx < 0 || (peak-trough)/peak < k.DrawdownTrigger || peakIdx >= len(bars)-1 {
		return nil
	}
	last := len(bars) - 1
	if last <= troughIdx || bars[last].Close <= bars[last-1].Close {
		return nil
	}
	switch k.Mode {
	case "rapid":
		// next rising bar after the trough is eligible immediately
	case "cooldown":
		if k.CooldownBars <= 0 || last-troughIdx < k.CooldownBars {
			return nil
		}
	case "stop":
		return nil
	default:
		return nil
	}
	return &domain.Decision{Kind: domain.DecisionEnter, Instrument: instrument, Side: domain.Long,
		RiskUSDT: 0, Reason: "C108 Reentry:" + k.Mode}
}

func KRAC108krC108Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
