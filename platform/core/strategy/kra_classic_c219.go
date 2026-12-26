package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KraClassicC219 implements a simple Ichimoku-inspired trend filter.
// For each new bar, it decides whether to enter a long or short position
// when the trend direction changes.
// It deliberately uses a lightweight moving‑average comparison to avoid
// the complexity of a full Ichimoku calculation, but the logical
// intent mirrors the filter used in the original research.

type KraClassicC219 struct {
	closes  []float64
	trend   *bool // nil: no trend yet, true: bullish, false: bearish
	id      string
	version int
}

func NewKraClassicC219() *KraClassicC219 {
	return &KraClassicC219{id: "c219", version: 1}
}

func (s *KraClassicC219) ID() string   { return s.id }
func (s *KraClassicC219) Version() int { return s.version }

// OnBar receives a market bar and returns positions to take based on a
// simple trend change detection. The trend is determined by comparing the
// current close to the average of the last ten closes. When the
// direction changes from bullish to bearish or vice versa, an enter
// decision is produced. The decision carries a minimal risk profile.
func (s *KraClassicC219) OnBar(ctx interface{}, bar domain.Bar) []domain.Decision {
	s.closes = append(s.closes, bar.Close)
	if len(s.closes) < 10 {
		// Not enough data to establish a trend.
		return []domain.Decision{{Kind: domain.DecisionWait, Instrument: bar.Instrument}}
	}
	// Compute average of last 10 closes.
	sum := 0.0
	for i := len(s.closes) - 10; i < len(s.closes); i++ {
		sum += s.closes[i]
	}
	avg := sum / 10.0
	bullish := bar.Close > avg

	if s.trend == nil {
		st := bullish
		s.trend = &st
		return []domain.Decision{{Kind: domain.DecisionWait, Instrument: bar.Instrument}}
	}
	if bullish && !(*s.trend) {
		// Trend flipped to bullish.
		s.trend = ptrBool(true)
		return []domain.Decision{{Kind: domain.DecisionEnter, Instrument: bar.Instrument, Side: domain.Long, RiskUSDT: 100, Stop: 0}}
	}
	if !bullish && *s.trend {
		// Trend flipped to bearish.
		s.trend = ptrBool(false)
		return []domain.Decision{{Kind: domain.DecisionEnter, Instrument: bar.Instrument, Side: domain.Short, RiskUSDT: 100, Stop: 0}}
	}
	return []domain.Decision{{Kind: domain.DecisionWait, Instrument: bar.Instrument}}
}

func ptrBool(v bool) *bool { return &v }
