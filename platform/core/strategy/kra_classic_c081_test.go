package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestKRAC081KRAClassicC081_ValidDecision(t *testing.T) {
	ctx := Context{Instrument: "BTCUSDT", NowMs: 0, EquityUSDT: 50000}
	bar := domain.Bar{Instrument: "BTCUSDT", Interval: "1m", OpenTime: 0, CloseTime: 0, Open: 95, High: 105, Low: 90, Close: 105, Volume: 0, QuoteVolume: 0, TakerBuyQuote: 0}
	strat := KRAC081NewKRAClassicC081(1000, 10)

	decisions := strat.OnBar(ctx, bar)
	if len(decisions) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(decisions))
	}
	d := decisions[0]
	if d.Kind != domain.DecisionEnter {
		t.Errorf("expected kind %v, got %v", domain.DecisionEnter, d.Kind)
	}
	if d.Side != domain.Long {
		t.Errorf("expected side %v, got %v", domain.Long, d.Side)
	}
	if d.RiskUSDT != 1000 {
		t.Errorf("expected risk %v, got %v", 1000, d.RiskUSDT)
	}
	expectedStop := bar.Close - 10
	if d.Stop != expectedStop {
		t.Errorf("expected stop %v, got %v", expectedStop, d.Stop)
	}
}

func TestKRAC081KRAClassicC081_ZeroStopLoss(t *testing.T) {
	ctx := Context{EquityUSDT: 50000}
	bar := domain.Bar{Instrument: "BTCUSDT", Open: 100, Close: 110}
	strat := KRAC081NewKRAClassicC081(1000, 0)
	decisions := strat.OnBar(ctx, bar)
	if len(decisions) != 0 {
		t.Fatalf("expected 0 decisions for zero stop loss, got %d", len(decisions))
	}
}

func TestKRAC081KRAClassicC081_NegativePrice(t *testing.T) {
	ctx := Context{EquityUSDT: 50000}
	bar := domain.Bar{Instrument: "BTCUSDT", Open: 100, Close: -10}
	strat := KRAC081NewKRAClassicC081(1000, 10)
	decisions := strat.OnBar(ctx, bar)
	if len(decisions) != 0 {
		t.Fatalf("expected 0 decisions for negative price, got %d", len(decisions))
	}
}

func TestKRAC081KRAClassicC081_OverCapacity(t *testing.T) {
	ctx := Context{EquityUSDT: 50000}
	bar := domain.Bar{Instrument: "BTCUSDT", Open: 100, Close: 110}
	// 6000 > 10% of 50000 = 5000
	strat := KRAC081NewKRAClassicC081(6000, 10)
	decisions := strat.OnBar(ctx, bar)
	if len(decisions) != 0 {
		t.Fatalf("expected 0 decisions for over‑capacity risk, got %d", len(decisions))
	}
}

func TestKRAC081KRAClassicC081_Registry(t *testing.T) {
	strat := KRAC081NewKRAClassicC081(1000, 10)
	reg := NewRegistry()
	if err := reg.Register(strat); err != nil {
		t.Fatalf("registration failed: %v", err)
	}
	found, ok := reg.Resolve("kra_classic_c081", 1)
	if !ok || found == nil {
		t.Fatalf("strategy not found in registry")
	}
	// Verify ID and Version
	if found.ID() != "kra_classic_c081" || found.Version() != 1 {
		t.Fatalf("registry reported wrong id/version: %v/%v", found.ID(), found.Version())
	}
}
