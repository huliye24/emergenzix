package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func TestKRAC004TSMomentumPositive(t *testing.T) {
	period := 3
	ts := KRAC004NewTSMOM(period)
	bars := []domain.Bar{
		{Instrument: "SYM", Close: 1.0},
		{Instrument: "SYM", Close: 2.0},
		{Instrument: "SYM", Close: 3.0},
		{Instrument: "SYM", Close: 5.0},
	}
	dec := ts.Decide(bars)
	if dec.Kind != domain.DecisionEnter {
		t.Fatalf("expected enter decision, got %s", dec.Kind)
	}
	if dec.Side != domain.Long {
		t.Fatalf("expected long side, got %s", dec.Side)
	}
}

func TestKRAC004TSMomentumNegative(t *testing.T) {
	period := 2
	ts := KRAC004NewTSMOM(period)
	bars := []domain.Bar{
		{Instrument: "SYM", Close: 5.0},
		{Instrument: "SYM", Close: 4.0},
		{Instrument: "SYM", Close: 3.0},
	}
	dec := ts.Decide(bars)
	if dec.Kind != domain.DecisionEnter {
		t.Fatalf("expected enter decision, got %s", dec.Kind)
	}
	if dec.Side != domain.Short {
		t.Fatalf("expected short side, got %s", dec.Side)
	}
}

func TestKRAC004TSMomentumZero(t *testing.T) {
	period := 1
	ts := KRAC004NewTSMOM(period)
	bars := []domain.Bar{
		{Instrument: "SYM", Close: 3.0},
		{Instrument: "SYM", Close: 3.0},
	}
	dec := ts.Decide(bars)
	if dec.Kind != domain.DecisionWait {
		t.Fatalf("expected wait decision, got %s", dec.Kind)
	}
}

func TestKRAC004TSMomentumInsufficient(t *testing.T) {
	period := 5
	ts := KRAC004NewTSMOM(period)
	bars := []domain.Bar{{Instrument: "SYM", Close: 1.0}}
	dec := ts.Decide(bars)
	if dec.Kind != domain.DecisionWait {
		t.Fatalf("expected wait decision, got %s", dec.Kind)
	}
}
