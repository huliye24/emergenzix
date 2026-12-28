package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestKRAC093C093StopFirst(t *testing.T) {
	strat := KRAC093NewC093Strategy(100, 95)
	bars := []domain.Bar{
		{Instrument: "BTC", Interval: "1m", Low: 104, Close: 104, High: 104, Open: 104, OpenTime: 0, CloseTime: 0, Volume: 0, QuoteVolume: 0, TakerBuyQuote: 0},
		{Instrument: "BTC", Interval: "1m", Low: 100, Close: 100, High: 100, Open: 100, OpenTime: 0, CloseTime: 0, Volume: 0, QuoteVolume: 0, TakerBuyQuote: 0},
		{Instrument: "BTC", Interval: "1m", Low: 94, Close: 94, High: 94, Open: 94, OpenTime: 0, CloseTime: 0, Volume: 0, QuoteVolume: 0, TakerBuyQuote: 0},
	}

	// First bar – no action
	if decisions := strat.OnBar(KRAC093C093Context{}, bars[0]); decisions != nil {
		t.Fatalf("expected no decision on first bar, got %v", decisions)
	}

	// Second bar – stop triggers
	decisions := strat.OnBar(KRAC093C093Context{}, bars[1])
	if len(decisions) != 1 {
		t.Fatalf("expected one decision on second bar, got %d", len(decisions))
	}
	if decisions[0].Reason != "stop" {
		t.Errorf("expected stop reason, got %s", decisions[0].Reason)
	}

	// Third bar – liquidation triggers (but position is closed; for this pure logic test we still expect liquidation)
	decisions = strat.OnBar(KRAC093C093Context{}, bars[2])
	if len(decisions) != 1 {
		t.Fatalf("expected one decision on third bar, got %d", len(decisions))
	}
	if decisions[0].Reason != "liquidation" {
		t.Errorf("expected liquidation reason on third bar, got %s", decisions[0].Reason)
	}
}

func TestKRAC093C093LiquidationFirst(t *testing.T) {
	strat := KRAC093NewC093Strategy(100, 95)
	bars := []domain.Bar{
		{Instrument: "BTC", Interval: "1m", Low: 104, Close: 104, High: 104, Open: 104, OpenTime: 0, CloseTime: 0, Volume: 0, QuoteVolume: 0, TakerBuyQuote: 0},
		{Instrument: "BTC", Interval: "1m", Low: 94, Close: 94, High: 94, Open: 94, OpenTime: 0, CloseTime: 0, Volume: 0, QuoteVolume: 0, TakerBuyQuote: 0},
	}
	// First bar – no action
	if decisions := strat.OnBar(KRAC093C093Context{}, bars[0]); decisions != nil {
		t.Fatalf("expected no decision on first bar, got %v", decisions)
	}
	// Second bar – liquidation triggers before stop
	decisions := strat.OnBar(KRAC093C093Context{}, bars[1])
	if len(decisions) != 1 {
		t.Fatalf("expected one decision on second bar, got %d", len(decisions))
	}
	if decisions[0].Reason != "liquidation" {
		t.Errorf("expected liquidation reason, got %s", decisions[0].Reason)
	}
}
