package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
	"time"
)

func TestKRAClassicC269(t *testing.T) {
	strat := NewKRAClassicC269()
	if strat.ID() != "c269" {
		t.Errorf("expected ID 'c269', got %s", strat.ID())
	}
	if strat.Version() != 1 {
		t.Errorf("expected Version 1, got %d", strat.Version())
	}

	ctx := Context{Instrument: "BTCUSDT", NowMs: time.Now().UnixMilli(), EquityUSDT: 10000}
	bar := domain.Bar{
		Instrument:    "BTCUSDT",
		Interval:      "1m",
		OpenTime:      0,
		CloseTime:     1000,
		Open:          100,
		High:          105,
		Low:           99,
		Close:         102,
		Volume:        500000,
		QuoteVolume:   2000000,
		TakerBuyQuote: 0,
	}

	decisions := strat.OnBar(ctx, bar)
	if len(decisions) != 0 {
		t.Errorf("expected no decisions, got %d", len(decisions))
	}
}
