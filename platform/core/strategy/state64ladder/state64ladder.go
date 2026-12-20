package state64ladder

import (
	"fmt"

	"github.com/huliye24/emergenzix/platform/core/domain"
	"github.com/huliye24/emergenzix/platform/core/feature/state64"
)

// Config defines strategy parameters.
type Config struct {
	ATRStop         float64
	AddATR          float64
	TrancheRiskUSDT float64
	MaxTranches     int
}

// DefaultConfig returns sensible defaults for the state64 ladder strategy.
func DefaultConfig() Config {
	return Config{
		ATRStop:         2.5,
		AddATR:          0.5,
		TrancheRiskUSDT: 5,
		MaxTranches:     4,
	}
}

// Decide computes a ladder strategy decision from a state64 snapshot and existing
// tranches. The function is pure: same inputs => same outputs.
// It never places orders, calculates position size, approves risk, or calls
// an exchange.
func Decide(instrument string, state state64.State64, price float64,
	existing []domain.Tranche, cfg Config) domain.Decision {

	// Invalid state: fail closed with Wait.
	if state.ATR14 <= 0 || price <= 0 {
		return domain.Decision{
			Kind: domain.DecisionWait,
			Reason: fmt.Sprintf("invalid state: ATR14=%.2f price=%.2f",
				state.ATR14, price),
		}
	}

	side := state.Side()
	trancheSide := func() domain.Side {
		if len(existing) == 0 {
			return 0 // Flat
		}
		return existing[len(existing)-1].Side
	}

	// Rule 1: Flat state with no position or position on opposite side
	// => Exit or Wait.
	if side.IsFlat() {
		if len(existing) > 0 {
			return domain.Decision{
				Kind:       domain.DecisionExit,
				Instrument: existing[0].Instrument,
				Side:       existing[0].Side,
				RiskUSDT:   existing[0].RiskUSDT,
				Reason:     "state flat, exit open tranches",
			}
		}
		return domain.Decision{
			Kind:   domain.DecisionWait,
			Reason: "state flat with no position => wait",
		}
	}

	// Rule 2: Existing tranches and side differs => Exit.
	if len(existing) > 0 && side != domain.Flat && side != trancheSide() {
		return domain.Decision{
			Kind:       domain.DecisionExit,
			Instrument: existing[0].Instrument,
			Side:       trancheSide(),
			RiskUSDT:   existing[0].RiskUSDT,
			Reason:     fmt.Sprintf("side changed from %s to %s => exit", trancheSide(), side),
		}
	}

	// Rule 3: No existing tranches and side is Long/Short => Enter.
	if len(existing) == 0 {
		stop := price - float64(side)*cfg.ATRStop*state.ATR14
		return domain.Decision{
			Kind:       domain.DecisionEnter,
			Instrument: instrument,
			Side:       side,
			RiskUSDT:   cfg.TrancheRiskUSDT,
			Stop:       stop,
			Reason: fmt.Sprintf(
				"state %s, no position, enter with stop %.2f (atr*%.1f=%.2f)",
				side, stop, cfg.ATRStop, cfg.ATRStop*state.ATR14),
		}
	}

	// Access prev safely - we guarantee len>0 now
	prev := existing[len(existing)-1]

	// Rule 4: Existing tranches, side matches. Check add conditions.
	if len(existing) >= cfg.MaxTranches {
		return domain.Decision{
			Kind:   domain.DecisionWait,
			Reason: fmt.Sprintf("max tranches (%d) reached, wait", cfg.MaxTranches),
		}
	}

	// Check if price moved favorably by at least AddATR.
	favorable := (price - prev.Entry) * float64(side)
	if favorable >= cfg.AddATR*state.ATR14 {
		// Each tranche is independently stopped from its own entry price.
		stop := price - float64(side)*cfg.ATRStop*state.ATR14
		return domain.Decision{
			Kind:       domain.DecisionAdd,
			Instrument: instrument,
			Side:       side,
			RiskUSDT:   cfg.TrancheRiskUSDT,
			Stop:       stop,
			Reason: fmt.Sprintf(
				"favorable move %.2f >= add trigger %.2f, add",
				favorable, cfg.AddATR*state.ATR14),
		}
	}

	// Never average down.
	return domain.Decision{
		Kind: domain.DecisionWait,
		Reason: fmt.Sprintf("no favorable move, wait (favorable=%.2f, target=%.2f)",
			favorable, cfg.AddATR*state.ATR14),
	}
}
