package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// C093Strategy determines whether a forced liquidation or a stop order occurs first.
// It represents a deterministic test scenario for KRA C093.
// The strategy simply inspects a trading bar.
// If the bar.Low is below the liquidation threshold, a liquidation decision is returned.
// Otherwise, if Low is below the stop threshold, a stop decision is returned.
// The decision ordering respects liquidation priority.
type KRAC093C093Context struct {
	EquityUSDT float64
}

type KRAC093C093Strategy struct {
	stopPrice        float64
	liquidationPrice float64
}

// NewC093Strategy returns an instance with the provided thresholds.
// If liquidation is zero, it defaults to stop.
func KRAC093NewC093Strategy(stop, liquidation float64) *KRAC093C093Strategy {
	if liquidation == 0 {
		liquidation = stop
	}
	return &KRAC093C093Strategy{stopPrice: stop, liquidationPrice: liquidation}
}

func (s *KRAC093C093Strategy) ID() string   { return "C093" }
func (s *KRAC093C093Strategy) Version() int { return 1 }

// OnBar generates one exit decision based on bar.Low.
// Liquidation has higher priority than stop.
func (s *KRAC093C093Strategy) OnBar(_ KRAC093C093Context, bar domain.Bar) []domain.Decision {
	if bar.Low <= s.liquidationPrice {
		return []domain.Decision{domain.Decision{Kind: domain.DecisionExit, Instrument: bar.Instrument, Side: domain.Long, Stop: s.liquidationPrice, Reason: "liquidation"}}
	}
	if bar.Low <= s.stopPrice {
		return []domain.Decision{domain.Decision{Kind: domain.DecisionExit, Instrument: bar.Instrument, Side: domain.Long, Stop: s.stopPrice, Reason: "stop"}}
	}
	return nil
}
