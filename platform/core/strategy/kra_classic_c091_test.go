package strategy

import (
	"fmt"
	"math"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func KRAC091parseC091Notional(evidence string) (float64, error) {
	var n float64
	if _, err := fmt.Sscanf(evidence, "notional=%f", &n); err != nil {
		return 0, err
	}
	return n, nil
}

func TestKRAC091ClassicC091ApprovedDecision(t *testing.T) {
	strat, err := KRAC091NewClassicC091(1.0, 10.0)
	if err != nil {
		t.Fatal(err)
	}
	ctx := Context{Instrument: "BTCUSDT", EquityUSDT: 100}
	bar := domain.Bar{Instrument: "BTCUSDT", Close: 40000, Low: 39900}
	decisions := strat.OnBar(ctx, bar)
	if len(decisions) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(decisions))
	}
	dec := decisions[0]
	if dec.Kind != domain.DecisionEnter || dec.RiskUSDT != 1.0 || dec.Stop != 39900 {
		t.Fatalf("unexpected decision: %+v", dec)
	}
	notional, err := KRAC091parseC091Notional(dec.Evidence[0])
	if err != nil || math.Abs(notional-400) > 1e-6 {
		t.Fatalf("notional wrong: %v err=%v", notional, err)
	}
	if len(dec.Evidence) < 2 || dec.Evidence[1] != "margin=40.0000" {
		t.Fatalf("margin evidence wrong: %v", dec.Evidence)
	}
}

func TestKRAC091ClassicC091RejectMarginExceedsLeverage(t *testing.T) {
	strat, err := KRAC091NewClassicC091(1.0, 1.0)
	if err != nil {
		t.Fatal(err)
	}
	ctx := Context{Instrument: "BTCUSDT", EquityUSDT: 100}
	bar := domain.Bar{Instrument: "BTCUSDT", Close: 40000, Low: 39900}
	if decisions := strat.OnBar(ctx, bar); decisions != nil {
		t.Fatalf("margin exceeding equity must be rejected: %+v", decisions)
	}
}

func TestKRAC091ClassicC091InvalidInputs(t *testing.T) {
	if _, err := KRAC091NewClassicC091(0, 10); err == nil {
		t.Fatal("zero risk budget must reject")
	}
	if _, err := KRAC091NewClassicC091(1, 0); err == nil {
		t.Fatal("zero leverage must reject")
	}
	strat, _ := KRAC091NewClassicC091(1, 10)
	if decisions := strat.OnBar(Context{EquityUSDT: 100}, domain.Bar{Close: 100, Low: 100}); decisions != nil {
		t.Fatalf("empty stop distance must reject: %+v", decisions)
	}
}
