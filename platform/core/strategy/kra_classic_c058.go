package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	KRAC058id      = "C058"
	KRAC058version = 1
)

// KRAClassicC058 implements Strategy for straddle volatility simulation.
type KRAC058KRAClassicC058 struct{}

// ID returns the strategy ID.
func (k *KRAC058KRAClassicC058) ID() string { return KRAC058id }

// Version returns the strategy version.
func (k *KRAC058KRAClassicC058) Version() int { return KRAC058version }

// OnBar analyzes the bar and returns decisions based on volatility.
func (k *KRAC058KRAClassicC058) OnBar(ctx Context, bar domain.Bar) []domain.Decision {
	if bar.Close == 0 {
		return nil
	}
	vol := (bar.High - bar.Low) / bar.Close
	const threshold = 0.05
	if vol < threshold {
		return nil
	}
	// Simulate straddle: enter both long and short sides.
	decisions := []domain.Decision{
		{
			Kind:       domain.DecisionEnter,
			Instrument: bar.Instrument,
			Side:       domain.Long,
			RiskUSDT:   1000,
		},
		{
			Kind:       domain.DecisionEnter,
			Instrument: bar.Instrument,
			Side:       domain.Short,
			RiskUSDT:   1000,
		},
	}
	return decisions
}
