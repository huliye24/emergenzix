package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAClassicC278_IDAndVersion(t *testing.T) {
	st := &KRAClassicC278{}
	if st.ID() != "kra_classic_c278" {
		t.Fatalf("wrong ID: %s", st.ID())
	}
	if st.Version() != 1 {
		t.Fatalf("wrong version: %d", st.Version())
	}
}

func TestKRAClassicC278_Registry(t *testing.T) {
	reg := NewRegistry()
	if err := reg.Register(&KRAClassicC278{}); err != nil {
		t.Fatalf("register failed: %v", err)
	}

	st, ok := reg.Resolve("kra_classic_c278", 1)
	if !ok || st == nil {
		t.Fatalf("strategy not found in registry")
	}

	if st.ID() != "kra_classic_c278" {
		t.Fatalf("wrong strategy ID in registry")
	}

	// duplicate registration should error
	if err := reg.Register(&KRAClassicC278{}); err == nil {
		t.Fatalf("expected duplicate registration error")
	}
}

func TestKRAClassicC278_OnBar(t *testing.T) {
	st := &KRAClassicC278{}
	ctx := Context{Instrument: "BTCUSDT", NowMs: 1, EquityUSDT: 10000}
	bar := domain.Bar{Instrument: "BTCUSDT", Interval: "1m", Open: 0, High: 0, Low: 0, Close: 0}
	decs := st.OnBar(ctx, bar)
	if len(decs) != 0 {
		t.Fatalf("expected 0 decisions, got %d", len(decs))
	}
}
