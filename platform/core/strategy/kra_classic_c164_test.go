package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAC164KraClassicC164_IDAndVersion(t *testing.T) {
	s := KRAC164NewKraClassicC164()
	if got := s.ID(); got != "c164" {
		t.Fatalf("expected ID 'c164', got %s", got)
	}
	if got := s.Version(); got != 1 {
		t.Fatalf("expected version 1, got %d", got)
	}
}

func TestKRAC164KraClassicC164_StagedEntry(t *testing.T) {
	ctx := KRAC164C164Context{Instrument: "BTCUSDT", NowMs: 0, EquityUSDT: 100000}
	bars := []domain.Bar{
		{Instrument: "BTCUSDT", Interval: "1h", Open: 100, Close: 85}, // 15% drop -> panic
		{Instrument: "BTCUSDT", Interval: "1h", Open: 85, Close: 80},
		{Instrument: "BTCUSDT", Interval: "1h", Open: 80, Close: 75},
		{Instrument: "BTCUSDT", Interval: "1h", Open: 75, Close: 70},
	}

	k := KRAC164NewKraClassicC164()

	// Stage 0 – trigger panic
	d0 := k.OnBar(ctx, bars[0])
	if len(d0) != 1 {
		t.Fatalf("stage 0 expected 1 decision, got %d", len(d0))
	}
	if d0[0].RiskUSDT != 0.50*ctx.EquityUSDT {
		t.Fatalf("stage 0 risk expected %f, got %f", 0.50*ctx.EquityUSDT, d0[0].RiskUSDT)
	}

	// Stage 1
	d1 := k.OnBar(ctx, bars[1])
	if len(d1) != 1 {
		t.Fatalf("stage 1 expected 1 decision, got %d", len(d1))
	}
	if d1[0].RiskUSDT != 0.25*ctx.EquityUSDT {
		t.Fatalf("stage 1 risk expected %f, got %f", 0.25*ctx.EquityUSDT, d1[0].RiskUSDT)
	}

	// Stage 2
	d2 := k.OnBar(ctx, bars[2])
	if len(d2) != 1 {
		t.Fatalf("stage 2 expected 1 decision, got %d", len(d2))
	}
	if d2[0].RiskUSDT != 0.25*ctx.EquityUSDT {
		t.Fatalf("stage 2 risk expected %f, got %f", 0.25*ctx.EquityUSDT, d2[0].RiskUSDT)
	}

	// No further stages after 3 entries
	d3 := k.OnBar(ctx, bars[3])
	if len(d3) != 0 {
		t.Fatalf("stage 3 expected 0 decisions, got %d", len(d3))
	}
}
