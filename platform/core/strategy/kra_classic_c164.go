package strategy

import (
	"fmt"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// C164Context defines strategy input for offline tests.
type KRAC164C164Context struct {
	Instrument string
	NowMs      int64
	EquityUSDT float64
}

// KraClassicC164 implements a panic‑phase staged entry strategy.
// It watches for a large price fall (panic) and then creates entry decisions
// in up to three stages with decreasing risk exposure.
//
// The strategy is deterministic and depends only on the input context and bar
// values, making it suitable for offline testing.
type KRAC164KraClassicC164 struct {
	panicDetected bool
	stage         int
}

func KRAC164NewKraClassicC164() *KRAC164KraClassicC164 {
	return &KRAC164KraClassicC164{}
}

// ID returns the unique identifier for this strategy.
func (k *KRAC164KraClassicC164) ID() string {
	return "c164"
}

// Version implements the Strategy interface versioning.
func (k *KRAC164KraClassicC164) Version() int {
	return 1
}

// OnBar evaluates a bar and may produce staged entry decisions after a
// panic identification event.
func (k *KRAC164KraClassicC164) OnBar(ctx KRAC164C164Context, bar domain.Bar) []domain.Decision {
	decisions := []domain.Decision{}
	// Detect panic: price drops more than 10% from open.
	if !k.panicDetected && bar.Open > 0 {
		if (bar.Open-bar.Close)/bar.Open >= 0.10 {
			k.panicDetected = true
			k.stage = 0
		}
	}

	if !k.panicDetected {
		return decisions
	}

	// Stage logic: 3 stages with decreasing risk exposure.
	var riskUSDT float64
	switch k.stage {
	case 0:
		riskUSDT = 0.50 * ctx.EquityUSDT
	case 1:
		riskUSDT = 0.25 * ctx.EquityUSDT
	case 2:
		riskUSDT = 0.25 * ctx.EquityUSDT
	default:
		return decisions
	}

	reason := fmt.Sprintf("panic stage %d", k.stage)
	decision := domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: ctx.Instrument,
		Side:       domain.Long,
		RiskUSDT:   riskUSDT,
		Stop:       bar.Close * 0.98, // 2% trailing stop for demo
		Phase:      domain.PhaseEarly,
		Reason:     reason,
	}
	decisions = append(decisions, decision)

	k.stage++
	return decisions
}
