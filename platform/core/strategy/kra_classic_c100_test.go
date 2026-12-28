package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAC100C100EnterDecision(t *testing.T) {
	strategy := &KRAC100KRAClassicC100{}
	bar := domain.Bar{Instrument: "BTCUSDT", Open: 100, Close: 105}
	decisions := strategy.OnBar(nil, bar)
	if len(decisions) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(decisions))
	}
	d := decisions[0]
	if d.Kind != domain.DecisionEnter {
		t.Errorf("expected enter decision, got %v", d.Kind)
	}
	if d.Side != domain.Long {
		t.Errorf("expected long side, got %v", d.Side)
	}
	if d.RiskUSDT != 100 {
		t.Errorf("expected risk 100, got %v", d.RiskUSDT)
	}
}

func TestKRAC100C100NoDecision(t *testing.T) {
	strategy := &KRAC100KRAClassicC100{}
	bar := domain.Bar{Instrument: "BTCUSDT", Open: 105, Close: 100}
	decisions := strategy.OnBar(nil, bar)
	if len(decisions) != 0 {
		t.Fatalf("expected 0 decisions, got %d", len(decisions))
	}
}
