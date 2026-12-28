package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAC070KraClassicC070_OnBar_MinimumLiquidity(t *testing.T) {
	k := KRAC070NewKraClassicC070(1000)
	ctxLow := Context{Instrument: "USDT-BTC", NowMs: 0, EquityUSDT: 900}
	bar := domain.Bar{Instrument: "USDT-BTC"}
	decisions := k.OnBar(ctxLow, bar)
	if len(decisions) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(decisions))
	}
	if decisions[0].Kind != domain.DecisionExit {
		t.Fatalf("expected DecisionExit, got %s", decisions[0].Kind)
	}
	if decisions[0].Reason != "collateral below threshold" {
		t.Fatalf("unexpected reason: %s", decisions[0].Reason)
	}

	ctxHigh := Context{Instrument: "USDT-BTC", NowMs: 0, EquityUSDT: 1100}
	decisions = k.OnBar(ctxHigh, bar)
	if len(decisions) != 0 {
		t.Fatalf("expected 0 decisions, got %d", len(decisions))
	}
}
