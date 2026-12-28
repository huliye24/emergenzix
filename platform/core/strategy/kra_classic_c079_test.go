package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAC079KRAClassicC079IDAndVersion(t *testing.T) {
	s := &KRAC079KRAClassicC079{}
	if got, want := s.ID(), "kra_classic_c079"; got != want {
		t.Errorf("ID() = %s, want %s", got, want)
	}
	if got, want := s.Version(), 1; got != want {
		t.Errorf("Version() = %d, want %d", got, want)
	}
}

func TestKRAC079KRAClassicC079Decisions(t *testing.T) {
	s := &KRAC079KRAClassicC079{}
	ctx := Context{Instrument: "BTCUSD", NowMs: 0, EquityUSDT: 100000}

	// Bar with high volume and a price increase
	barUp := domain.Bar{Instrument: "BTCUSD", Open: 100.0, Close: 102.0, Volume: 2000.0}
	decisionsUp := s.OnBar(ctx, barUp)
	if len(decisionsUp) != 1 || decisionsUp[0].Side != domain.Long {
		t.Fatalf("expected one long decision, got %v", decisionsUp)
	}

	// Bar with low volume
	barLowVol := domain.Bar{Instrument: "BTCUSD", Open: 100.0, Close: 110.0, Volume: 500.0}
	decisionsNone := s.OnBar(ctx, barLowVol)
	if len(decisionsNone) != 0 {
		t.Fatalf("expected no decisions for low volume, got %v", decisionsNone)
	}

	// Bar with high volume and a price decrease
	barDown := domain.Bar{Instrument: "BTCUSD", Open: 100.0, Close: 98.0, Volume: 2000.0}
	decisionsDown := s.OnBar(ctx, barDown)
	if len(decisionsDown) != 1 || decisionsDown[0].Side != domain.Short {
		t.Fatalf("expected one short decision, got %v", decisionsDown)
	}
}
