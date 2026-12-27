package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAC159KRAClassicC159_HighLiquidityEnter(t *testing.T) {
	strategy := &KRAC159KRAClassicC159{}
	ctx := KRAC159C159Context{EquityUSDT: 100_000}
	bar := domain.Bar{Instrument: "BTCUSDT", Volume: 500_000}

	decisions := strategy.OnBar(ctx, bar)
	if len(decisions) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(decisions))
	}
	dec := decisions[0]
	if dec.Kind != domain.DecisionEnter {
		t.Fatalf("expected enter decision, got %s", dec.Kind)
	}
	if dec.Instrument != "BTCUSDT" {
		t.Fatalf("expected instrument BTCUSDT, got %s", dec.Instrument)
	}
	if dec.Side != domain.Long {
		t.Fatalf("expected long side, got %s", dec.Side)
	}
	expectedRisk := 100_000 * (0.5 / 1_000_000 * 1_000_000) * 0.01 // 0.5 is weight
	// weight is volume / threshold = 0.5
	if dec.RiskUSDT != expectedRisk {
		t.Fatalf("unexpected risk USDT: got %f, want %f", dec.RiskUSDT, expectedRisk)
	}
}

func TestKRAC159KRAClassicC159_LowLiquidityWait(t *testing.T) {
	strategy := &KRAC159KRAClassicC159{}
	ctx := KRAC159C159Context{EquityUSDT: 100_000}
	bar := domain.Bar{Instrument: "BTCUSDT", Volume: 50_000}

	decisions := strategy.OnBar(ctx, bar)
	if len(decisions) != 0 {
		t.Fatalf("expected 0 decisions for low liquidity, got %d", len(decisions))
	}
}
