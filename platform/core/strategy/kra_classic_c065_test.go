package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestKRAC065KRAClassicC065Meta(t *testing.T) {
	k := KRAC065KRAClassicC065{}
	if got := k.ID(); got != "cla_c065" {
		t.Fatalf("ID = %s, want cla_c065", got)
	}
	if got := k.Version(); got != 1 {
		t.Fatalf("Version = %d, want 1", got)
	}
}

func TestKRAC065KRAClassicC065OnBarEmpty(t *testing.T) {
	k := KRAC065KRAClassicC065{}
	ctx := Context{Instrument: "BTCUSDT", NowMs: 0, EquityUSDT: 1000}
	bar := domain.Bar{Instrument: "BTCUSDT", Interval: "1m", OpenTime: 0, CloseTime: 0, Open: 100, Close: 100}
	decisions := k.OnBar(ctx, bar)
	if len(decisions) != 0 {
		t.Fatalf("expected 0 decisions, got %d", len(decisions))
	}
}
