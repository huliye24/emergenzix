package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
)

const (
	VolatilityThreshold = 0.15
	LiquidityThreshold  = 1000.0
	SignalThreshold     = 0.005
)

type NoTradeWaitStrategy struct{}

func (NoTradeWaitStrategy) ID() string   { return "C224-NoTradeWait" }
func (NoTradeWaitStrategy) Version() int { return 1 }

func (n NoTradeWaitStrategy) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	// Avoid division by zero.
	if bar.Open == 0 {
		return nil
	}
	// Liquidity check first to prioritize low volume situations.
	if bar.Volume < LiquidityThreshold {
		return []domain.Decision{{
			Kind:       domain.DecisionWait,
			Instrument: bar.Instrument,
			Side:       domain.Flat,
			Reason:     "Liquidity degradation",
		}}
	}
	// Volatility check
	volatility := (bar.High - bar.Low) / bar.Open
	if volatility > VolatilityThreshold {
		return []domain.Decision{{
			Kind:       domain.DecisionWait,
			Instrument: bar.Instrument,
			Side:       domain.Flat,
			Reason:     "Overvolatility",
		}}
	}
	// Signal strength
	signal := (bar.Close - bar.Open) / bar.Open
	if math.Abs(signal) < SignalThreshold {
		return []domain.Decision{{
			Kind:       domain.DecisionWait,
			Instrument: bar.Instrument,
			Side:       domain.Flat,
			Reason:     "Insufficient signal",
		}}
	}
	return nil
}
