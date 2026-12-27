package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAClassicC230(t *testing.T) {
	registry := NewRegistry()
	strategyInstance := &KRAClassicC230{}
	err := registry.Register(strategyInstance)
	if err != nil {
		t.Fatalf("failed to register strategy: %v", err)
	}

	baseCtx := Context{Instrument: "BTCUSDT", NowMs: 0, EquityUSDT: 10000}

	// Bullish bar: expect no decision.
	bullBar := domain.Bar{Instrument: "BTCUSDT", Open: 100, Close: 105}
	decs := strategyInstance.OnBar(baseCtx, bullBar)
	if len(decs) != 0 {
		t.Errorf("expected no decision on bullish bar, got %d", len(decs))
	}

	// Bearish bar: expect one long entry decision.
	bearBar := domain.Bar{Instrument: "BTCUSDT", Open: 105, Close: 95}
	decs = strategyInstance.OnBar(baseCtx, bearBar)
	if len(decs) != 1 {
		t.Fatalf("expected one decision on bearish bar, got %d", len(decs))
	}

	dec := decs[0]
	if dec.Kind != domain.DecisionEnter {
		t.Errorf("expected DecisionEnter, got %s", dec.Kind)
	}
	if dec.Side != domain.Long {
		t.Errorf("expected side Long, got %s", dec.Side)
	}
	if dec.RiskUSDT != baseCtx.EquityUSDT*0.01 {
		t.Errorf("expected risk %f, got %f", baseCtx.EquityUSDT*0.01, dec.RiskUSDT)
	}
}
