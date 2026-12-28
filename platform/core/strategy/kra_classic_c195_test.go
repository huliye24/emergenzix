package strategy

import (
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestC195RegisterAndResolve(t *testing.T) {
	r := NewRegistry()

	c := C195{}
	if err := r.Register(c); err != nil {
		t.Fatalf("registration failed: %v", err)
	}

	if s, ok := r.Resolve("C195", 1); !ok {
		t.Fatalf("strategy not resolved")
	} else if s.ID() != "C195" {
		t.Fatalf("resolved wrong id: %s", s.ID())
	}
}

func TestC195OnBar(t *testing.T) {
	r := NewRegistry()
	c := C195{}
	_ = r.Register(c)

	bar := domain.Bar{Instrument: "TICK", Close: 200}
	ctx := Context{Instrument: "TICK", NowMs: 0, EquityUSDT: 0}

	decisions := c.OnBar(ctx, bar)

	expected := []domain.Decision{{
		Kind:       domain.DecisionEnter,
		Instrument: "TICK",
		Side:       domain.Long,
		RiskUSDT:   1000.0,
		Stop:       190.0,
	}}

	if !reflect.DeepEqual(decisions, expected) {
		t.Fatalf("expected %v, got %v", expected, decisions)
	}
}
