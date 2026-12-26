package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestKRAClassicC262_Identity(t *testing.T) {
	strategy := NewKRAClassicC262()
	if strategy.ID() != "kra_classic_c262" {
		t.Fatalf("expected ID 'kra_classic_c262', got %s", strategy.ID())
	}
	if strategy.Version() != 1 {
		t.Fatalf("expected Version 1, got %d", strategy.Version())
	}
}

func TestKRAClassicC262_OnBarNoDecision(t *testing.T) {
	strategy := NewKRAClassicC262()
	ctx := Context{Instrument: "TEST", NowMs: 0, EquityUSDT: 0}
	bar := domain.Bar{Instrument: "TEST", Interval: "1m", OpenTime: 0, CloseTime: 1000, Open: 0, High: 0, Low: 0, Close: 0, Volume: 0, QuoteVolume: 0, TakerBuyQuote: 0}
	decisions := strategy.OnBar(ctx, bar)
	if len(decisions) != 0 {
		t.Fatalf("expected 0 decisions, got %d", len(decisions))
	}
}
