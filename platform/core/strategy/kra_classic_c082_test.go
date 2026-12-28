package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAC082KRAClassicC082MirrorProfitAdd(t *testing.T) {
	k := &KRAC082KRAClassicC082{Step: 4}
	up := []domain.Bar{{Close: 100}, {Close: 105}}
	down := []domain.Bar{{Close: 100}, {Close: 95}}
	if d := k.EvalSide(up, "long", "BTC"); d == nil || d.Side != domain.Long {
		t.Fatalf("long profit add wrong: %+v", d)
	}
	if d := k.EvalSide(down, "short", "BTC"); d == nil || d.Side != domain.Short {
		t.Fatalf("short profit add wrong: %+v", d)
	}
	if d := k.EvalSide(down, "long", "BTC"); d != nil {
		t.Fatalf("adverse long move must not add: %+v", d)
	}
	if d := k.EvalSide(up, "short", "BTC"); d != nil {
		t.Fatalf("adverse short move must not add: %+v", d)
	}
}

func TestKRAC082KRAClassicC082BoundsInvalidAndNoMutation(t *testing.T) {
	k := &KRAC082KRAClassicC082{Step: 5}
	small := []domain.Bar{{Close: 100}, {Close: 103}}
	if d := k.EvalSide(small, "long", "BTC"); d != nil {
		t.Fatalf("move below step must not add: %+v", d)
	}
	if d := k.Evaluate([]domain.Bar{{Close: 100}}, "BTC"); d != nil {
		t.Fatalf("insufficient bars must return nil: %+v", d)
	}
	if d := (&KRAC082KRAClassicC082{Step: 0}).Evaluate([]domain.Bar{{Close: 100}, {Close: 110}}, "BTC"); d != nil {
		t.Fatalf("invalid step must return nil: %+v", d)
	}
	bad := []domain.Bar{{Close: 100}, {Close: -1}}
	if d := k.Evaluate(bad, "BTC"); d != nil {
		t.Fatalf("invalid price must return nil: %+v", d)
	}
	if bad[0].Close != 100 || bad[1].Close != -1 {
		t.Fatal("input mutated")
	}
}
