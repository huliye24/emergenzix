package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestC216StrategyRegistry(t *testing.T) {
	reg := NewRegistry()
	c := &KRAClassicC216{}
	if err := reg.Register(c); err != nil {
		t.Fatalf("failed to register strategy: %v", err)
	}

	// Resolve should return the same strategy instance.
	s, ok := reg.Resolve("C216", 1)
	if !ok {
		t.Fatalf("strategy not found in registry")
	}
	if s.ID() != "C216" || s.Version() != 1 {
		t.Fatalf("strategy has wrong ID/Version: got %s/%d", s.ID(), s.Version())
	}

	// OnBar should return no decisions.
	ctx := Context{Instrument: "BTCUSDT", NowMs: 0, EquityUSDT: 100000}
	bar := domain.Bar{Instrument: "BTCUSDT", Close: 50000}
	decisions := s.OnBar(ctx, bar)
	if len(decisions) != 0 {
		t.Fatalf("expected 0 decisions, got %d", len(decisions))
	}
}

func TestDuplicateRegistration(t *testing.T) {
	reg := NewRegistry()
	c1 := &KRAClassicC216{}
	if err := reg.Register(c1); err != nil {
		t.Fatalf("register first instance failed: %v", err)
	}
	c2 := &KRAClassicC216{}
	if err := reg.Register(c2); err == nil {
		t.Fatalf("duplicate registration should have failed")
	}
}
