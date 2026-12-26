package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestKRAClassicC288Strategy(t *testing.T) {
	s := &KRAClassicC288{}

	if got, want := s.ID(), "kra_classic_c288"; got != want {
		t.Fatalf("ID() = %q, want %q", got, want)
	}

	if got, want := s.Version(), 1; got != want {
		t.Fatalf("Version() = %d, want %d", got, want)
	}

	// Provide minimal context and bar for OnBar invocation.
	ctx := Context{Instrument: "BTCUSD", NowMs: 0, EquityUSDT: 0}
	bar := domain.Bar{}

	decisions := s.OnBar(ctx, bar)
	if decisions != nil && len(decisions) != 0 {
		t.Fatalf("expected no decisions, got %d", len(decisions))
	}
}
