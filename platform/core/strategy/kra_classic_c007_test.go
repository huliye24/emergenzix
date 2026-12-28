package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAC007KRAClassicC007_OnBar_NoDecision(t *testing.T) {
	// Compile a simple registry and retrieve the strategy
	reg := NewRegistry()
	// Explicitly register the strategy to avoid duplicate errors during
	// sequential test runs. The init() routine registers it once per
	// package import; calling Register here is safe because a new Registry
	// is created locally.
	if err := reg.Register(&KRAC007KRAClassicC007{}); err != nil {
		t.Fatalf("registration failed: %v", err)
	}

	stripe, ok := reg.Resolve("kra_classic_c007", 1)
	if !ok {
		t.Fatalf("strategy not found in registry")
	}

	// Build a minimal context and bar
	ctx := Context{Instrument: "BTCUSD", NowMs: 1633072800000, EquityUSDT: 100000}
	bar := domain.Bar{Instrument: "BTCUSD", Interval: "1h", OpenTime: 1633072800000}

	decisions := stripe.OnBar(ctx, bar)
	if len(decisions) != 0 {
		t.Fatalf("expected no decisions, got %d", len(decisions))
	}
}
