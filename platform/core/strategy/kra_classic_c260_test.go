package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestC260IDAndVersion(t *testing.T) {
	s := &c260{}
	if s.ID() != "c260" {
		t.Fatalf("expected ID c260, got %q", s.ID())
	}
	if s.Version() != 1 {
		t.Fatalf("expected version 1, got %d", s.Version())
	}
}

func TestC260ReturnsExit(t *testing.T) {
	s := &c260{}
	ctx := Context{}
	bar := domain.Bar{Instrument: "BTCUSDT"}
	decs := s.OnBar(ctx, bar)
	if len(decs) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(decs))
	}
	d := decs[0]
	if d.Kind != domain.DecisionExit {
		t.Fatalf("expected kind EXIT, got %q", d.Kind)
	}
	if d.Side != domain.Long {
		t.Fatalf("expected side LONG, got %v", d.Side)
	}
	if d.Instrument != bar.Instrument {
		t.Fatalf("expected instrument %s, got %s", bar.Instrument, d.Instrument)
	}
}
