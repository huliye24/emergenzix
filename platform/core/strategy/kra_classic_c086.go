package strategy

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KraclassicC086 is a simple volatility‑adapted rollover strategy. It monitors the
// recent price change (volatility) over a short rolling window. If the average
// absolute change exceeds a threshold it signals a “roll” via a DecisionEnter;
// otherwise it returns DecisionWait.
//
// It deliberately does not create orders or interact with risk engines – it
// only produces the Decision list, matching the interface expected by the
// rest of the system.

type KRAC086KraClassicC086 struct {
	// windowSize defines how many bars are used to estimate volatility.
	windowSize int
	// threshold is the average absolute price change that triggers an enter.
	threshold float64

	lastClose float64
	window    []float64
}

// NewKraClassicC086 constructs an instance with default parameter values.
func KRAC086NewKraClassicC086() *KRAC086KraClassicC086 {
	return &KRAC086KraClassicC086{
		windowSize: 3,
		threshold:  0.5,
	}
}

func (k *KRAC086KraClassicC086) ID() string   { return "C086" }
func (k *KRAC086KraClassicC086) Version() int { return 1 }

func (k *KRAC086KraClassicC086) OnBar(c Context, bar domain.Bar) []domain.Decision {
	// Track rolling volatility: use absolute change in close price.
	var vol float64
	if k.lastClose != 0 {
		vol = math.Abs(bar.Close - k.lastClose)
	}
	k.lastClose = bar.Close

	// Append to window and maintain size.
	k.window = append(k.window, vol)
	if len(k.window) > k.windowSize {
		k.window = k.window[1:]
	}

	// Compute average volatility of the window.
	var sum float64
	for _, v := range k.window {
		sum += v
	}
	avg := 0.0
	if len(k.window) > 0 {
		avg = sum / float64(len(k.window))
	}

	// Decide.
	if avg > k.threshold {
		return []domain.Decision{{
			Kind:       domain.DecisionEnter,
			Instrument: bar.Instrument,
			Side:       domain.Long,
			RiskUSDT:   0,
			Reason:     "volatility spike",
		}}
	}
	return []domain.Decision{{
		Kind:       domain.DecisionWait,
		Instrument: bar.Instrument,
		Reason:     "volatility below threshold",
	}}
}
