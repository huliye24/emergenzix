package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestKRAC152KraClassicC152_FirstRedDay(t *testing.T) {
	strat := &KRAC152KraClassicC152{}
	instrument := "BTCUSDT"
	bars := []domain.Bar{
		{Instrument: instrument, Close: 100},
		{Instrument: instrument, Close: 102},
		{Instrument: instrument, Close: 104},
		{Instrument: instrument, Close: 103}, // first red day
		{Instrument: instrument, Close: 103.5},
	}
	var allDecisions []domain.Decision
	ctx := Context{Instrument: instrument, NowMs: 0, EquityUSDT: 10000}
	for _, b := range bars {
		decisions := strat.OnBar(ctx, b)
		allDecisions = append(allDecisions, decisions...)
	}
	if len(allDecisions) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(allDecisions))
	}
	d := allDecisions[0]
	if d.Kind != domain.DecisionEnter {
		t.Fatalf("expected DecisionEnter, got %s", d.Kind)
	}
	if d.Side != domain.Short {
		t.Fatalf("expected short side, got %s", d.Side)
	}
	if d.Instrument != instrument {
		t.Fatalf("instrument mismatch: expected %s, got %s", instrument, d.Instrument)
	}
	if d.Reason != "First Red Day detected" {
		t.Fatalf("unexpected reason: %s", d.Reason)
	}
}

func TestKRAC152KraClassicC152_NoRedDayBeforeThreshold(t *testing.T) {
	strat := &KRAC152KraClassicC152{}
	instrument := "ETHUSDT"
	bars := []domain.Bar{
		{Instrument: instrument, Close: 200},
		{Instrument: instrument, Close: 202},
		{Instrument: instrument, Close: 205},
	}
	ctx := Context{Instrument: instrument, NowMs: 0, EquityUSDT: 10000}
	for _, b := range bars {
		decisions := strat.OnBar(ctx, b)
		if len(decisions) != 0 {
			t.Fatalf("expected no decisions, got %d", len(decisions))
		}
	}
}
