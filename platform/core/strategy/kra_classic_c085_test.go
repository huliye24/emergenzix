package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAC085KRAClassicC085_Decide(t *testing.T) {
	ctx, err := NewGameMasterContext("AAPL", "Enter", 123456, 0x1, "phase1", 0.5, []string{"conv1"}, "stage1", 1622520000, "v1", []string{"order1"}, []string{"res1"}, "safe", false, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	strategy := KRAC085NewKRAClassicC085(100)
	d := strategy.Decide(ctx)

	if d.Kind != domain.DecisionReduce {
		t.Fatalf("expected kind %v, got %v", domain.DecisionReduce, d.Kind)
	}
	if d.RiskUSDT != 50 {
		t.Fatalf("expected risk 50, got %v", d.RiskUSDT)
	}
	if d.Stop != 25 {
		t.Fatalf("expected stop 25, got %v", d.Stop)
	}
	if d.Instrument != ctx.Symbol {
		t.Fatalf("instrument mismatch: expected %s got %s", ctx.Symbol, d.Instrument)
	}
	if d.Side != domain.Short {
		t.Fatalf("expected side Short, got %v", d.Side)
	}
}

func TestKRAC085KRAClassicC085_ZeroBaseRisk(t *testing.T) {
	// Verify that a zero base risk yields a zero risk decision.
	ctx, err := NewGameMasterContext("AAPL", "Enter", 123456, 0x1, "phase1", 0.5, []string{"conv1"}, "stage1", 1622520000, "v1", []string{"order1"}, []string{"res1"}, "safe", false, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	strategy := KRAC085NewKRAClassicC085(0)
	d := strategy.Decide(ctx)

	if d.RiskUSDT != 0 {
		t.Fatalf("expected risk 0, got %v", d.RiskUSDT)
	}
	if d.Stop != 0 {
		t.Fatalf("expected stop 0, got %v", d.Stop)
	}
}
