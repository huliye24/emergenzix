package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestT900x342KRAClassicC032IDAndVersion(t *testing.T) {
	k := &T900x342KRAClassicC032{}
	if id := k.ID(); id != "KRA-Classic-C032" {
		t.Errorf("expected ID %s, got %s", "KRA-Classic-C032", id)
	}
	if ver := k.Version(); ver != 1 {
		t.Errorf("expected version 1, got %d", ver)
	}
}

func TestT900x342KRAClassicC032OnBar(t *testing.T) {
	k := &T900x342KRAClassicC032{}

	barUp := domain.Bar{Open: 100.0, Close: 101.0, Instrument: "BTCUSD"}
	decisions := k.OnBar(Context{}, barUp)
	if len(decisions) != 1 {
		t.Fatalf("expected one decision, got %d", len(decisions))
	}
	dec := decisions[0]
	if dec.Side != domain.Long {
		t.Errorf("expected side %s, got %s", domain.Long, dec.Side)
	}
	if dec.Reason != "quality take" {
		t.Errorf("expected reason 'quality take', got %s", dec.Reason)
	}

	barDown := domain.Bar{Open: 100.0, Close: 99.0, Instrument: "BTCUSD"}
	decisions2 := k.OnBar(Context{}, barDown)
	if len(decisions2) != 0 {
		t.Fatalf("expected no decision when close <= open, got %d", len(decisions2))
	}
}
