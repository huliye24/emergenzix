package strategy

import (
	"fmt"
	"math"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
	"github.com/huliye24/emergenzix/platform/core/risk"
)

// parseNotional extracts the float value from evidence strings like "notional=123.4567".
func KRAC091parseNotional(evidence string) (float64, error) {
	var n float64
	if _, err := fmt.Sscanf(evidence, "notional=%f", &n); err != nil {
		return 0, err
	}
	return n, nil
}

func TestKRAC091ClassicC091_ApprovedDecision(t *testing.T) {
	eng, err := risk.New(risk.DefaultConfig())
	if err != nil {
		t.Fatalf("failed to create risk engine: %v", err)
	}
	strat, err := KRAC091NewClassicC091(eng)
	if err != nil {
		t.Fatalf("failed to create strategy: %v", err)
	}

	ctx := Context{Instrument: "BTCUSDT", EquityUSDT: 100}
	bar := domain.Bar{Instrument: "BTCUSDT", Close: 40000, Low: 39900}
	decisions := strat.OnBar(ctx, bar)
	if len(decisions) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(decisions))
	}
	dec := decisions[0]
	if dec.Kind != domain.DecisionEnter {
		t.Fatalf("expected enter decision, got %s", dec.Kind)
	}
	if dec.RiskUSDT != 1.0 {
		t.Fatalf("expected risk 1.0, got %f", dec.RiskUSDT)
	}
	if dec.Stop != 39900 {
		t.Fatalf("expected stop 39900, got %f", dec.Stop)
	}
	if len(dec.Evidence) == 0 {
		t.Fatalf("expected evidence, got none")
	}
	notional, err := KRAC091parseNotional(dec.Evidence[0])
	if err != nil {
		t.Fatalf("failed to parse notional: %v", err)
	}
	expectedNotional := 40000 * (1.0 / (40000 - 39900)) // 400
	if math.Abs(notional-expectedNotional) > 1e-6 {
		t.Fatalf("expected notional %.4f, got %.4f", expectedNotional, notional)
	}
}

func TestKRAC091ClassicC091_RejectRiskExceedsTranche(t *testing.T) {
	eng, err := risk.New(risk.DefaultConfig())
	if err != nil {
		t.Fatalf("failed to create risk engine: %v", err)
	}
	_, err = KRAC091NewClassicC091(eng)
	if err != nil {
		t.Fatalf("failed to create strategy: %v", err)
	}

	// Prepare a custom Request with risk exceeding tranche
	req := risk.Request{
		Instrument: "BTCUSDT",
		Side:       domain.Long,
		Entry:      40000,
		Stop:       39900,
		RiskUSDT:   eng.Config().TrancheRiskUSDT + 1, // exceed by 1
		EquityUSDT: 100,
		Existing:   []domain.Tranche{},
	}
	rd := eng.ApproveTranche(req)
	if rd.Approved {
		t.Fatalf("expected approval to fail for excessive risk, but got approved")
	}
}

func TestKRAC091ClassicC091_RejectMarginExceedsLeverage(t *testing.T) {
	eng, err := risk.New(risk.DefaultConfig())
	if err != nil {
		t.Fatalf("failed to create risk engine: %v", err)
	}
	// Craft request where notional exceeds leverage cap
	// RiskUSDT small but distance very small -> large qty; notional large
	req := risk.Request{
		Instrument: "BTCUSDT",
		Side:       domain.Long,
		Entry:      40000,
		Stop:       39999.9, // very close stop -> 0.1 distance
		RiskUSDT:   1.0,
		EquityUSDT: 100,
		Existing:   []domain.Tranche{},
	}
	rd := eng.ApproveTranche(req)
	if rd.Approved {
		t.Fatalf("expected approval to fail due to margin exceed, but got approved")
	}
}
