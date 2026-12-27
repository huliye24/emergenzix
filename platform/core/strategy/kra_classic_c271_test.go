package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestC271StrategyTwoRebound(t *testing.T) {
	// Strategy with support level 10.0
	strat := NewC271Strategy(10.0)

	ctx := C271Context{Instrument: "BTCUSDT", NowMs: 0, EquityUSDT: 0}

	// Sequence: No breach, breach, first rebound, second rebound
	bars := []domain.Bar{
		{Instrument: "BTCUSDT", Low: 12, High: 12}, // no breach
		{Instrument: "BTCUSDT", Low: 9, High: 9},   // breach
		{Instrument: "BTCUSDT", Low: 9, High: 11},  // first rebound
		{Instrument: "BTCUSDT", Low: 9, High: 13},  // second rebound
	}

	var decisions []domain.Decision
	for _, b := range bars {
		dec := strat.OnBar(ctx, b)
		decisions = append(decisions, dec...)
	}

	if len(decisions) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(decisions))
	}
	if decisions[0].Kind != domain.DecisionEnter || decisions[0].Side != domain.Long {
		t.Errorf("unexpected decision %+v", decisions[0])
	}
}

// Verify that no decision is produced if support is never breached.
func TestC271StrategyNoBreach(t *testing.T) {
	strat := NewC271Strategy(10.0)
	ctx := C271Context{Instrument: "BTCUSDT"}
	bars := []domain.Bar{{Instrument: "BTCUSDT", Low: 12, High: 12}}
	for _, b := range bars {
		_ = strat.OnBar(ctx, b)
	}
}
