package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAC097KRAClassicC097(t *testing.T) {
	// Create registry and register the strategy
	reg := NewRegistry()
	if err := reg.Register(KRAC097NewKRAClassicC097()); err != nil {
		t.Fatalf("register error: %v", err)
	}

	// Resolve by id and version
	strat, ok := reg.Resolve("C097Classic", 1)
	if !ok {
		t.Fatalf("strategy not found after registration")
	}

	// Verify ID and version
	if strat.ID() != "C097Classic" {
		t.Errorf("unexpected ID: got %s", strat.ID())
	}
	if strat.Version() != 1 {
		t.Errorf("unexpected version: got %d", strat.Version())
	}

	// OnBar should return nil (no decisions)
	decisions := strat.OnBar(Context{Instrument: "BTCUSD", NowMs: 0, EquityUSDT: 10000}, domain.Bar{})
	if len(decisions) != 0 {
		t.Errorf("expected no decisions, got %d", len(decisions))
	}

	// List should include the registered strategy
	list := reg.List()
	found := false
	for _, spec := range list {
		if spec.ID == "C097Classic" && spec.Version == 1 {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("registered strategy not present in list")
	}
}
