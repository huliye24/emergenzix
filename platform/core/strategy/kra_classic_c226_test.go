package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestKraClassicC226RegistryAndOnBar(t *testing.T) {
	reg := NewRegistry()
	strat := &KraClassicC226{}
	if err := reg.Register(strat); err != nil {
		t.Fatalf("registration failed: %v", err)
	}

	// Resolve should find the strategy
	if s, ok := reg.Resolve(strat.ID(), strat.Version()); !ok || s == nil {
		t.Fatalf("strategy not found in registry")
	}

	// Construct a dummy bar value
	bar := domain.Bar{Instrument: "BTCUSD", Open: 50000, Close: 51000}
	decs := strat.OnBar(Context{Instrument: "BTCUSD", NowMs: 0, EquityUSDT: 100000}, bar)
	if len(decs) != 0 {
		t.Fatalf("expected empty decision slice, got %d items", len(decs))
	}
}
