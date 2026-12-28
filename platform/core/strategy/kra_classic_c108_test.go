package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func KRAC108c108Bars() []domain.Bar {
	return []domain.Bar{{Instrument: "BTC", Close: 100}, {Instrument: "BTC", Close: 90}, {Instrument: "BTC", Close: 70}, {Instrument: "BTC", Close: 75}, {Instrument: "BTC", Close: 80}}
}

func TestKRAC108KRAClassicC108Rules(t *testing.T) {
	bars := KRAC108c108Bars()
	rapid := (&KRAC108KRAClassicC108{DrawdownTrigger: 0.2, Mode: "rapid"})
	if d := rapid.Evaluate(bars, "BTC"); d == nil || d.Reason != "C108 Reentry:rapid" {
		t.Fatalf("rapid reentry expected: %+v", d)
	}
	cooldown := (&KRAC108KRAClassicC108{DrawdownTrigger: 0.2, Mode: "cooldown", CooldownBars: 3})
	if d := cooldown.Evaluate(bars, "BTC"); d != nil {
		t.Fatalf("cooldown should still block: %+v", d)
	}
	stop := (&KRAC108KRAClassicC108{DrawdownTrigger: 0.2, Mode: "stop"})
	if d := stop.Evaluate(bars, "BTC"); d != nil {
		t.Fatalf("stop rule must not reenter: %+v", d)
	}
}

func TestKRAC108KRAClassicC108RepeatedLossAndNoDrawdown(t *testing.T) {
	repeat := (&KRAC108KRAClassicC108{DrawdownTrigger: 0.2, Mode: "rapid"})
	losing := []domain.Bar{{Close: 100}, {Close: 80}, {Close: 60}, {Close: 55}, {Close: 50}, {Close: 45}, {Close: 40}}
	if d := repeat.Evaluate(losing, "BTC"); d != nil {
		t.Fatalf("repeated losing path must remain blocked: %+v", d)
	}
	calm := (&KRAC108KRAClassicC108{DrawdownTrigger: 0.5, Mode: "rapid"})
	if d := calm.Evaluate(KRAC108c108Bars(), "BTC"); d != nil {
		t.Fatalf("drawdown below trigger must not reenter: %+v", d)
	}
	if d := repeat.Evaluate(nil, "BTC"); d != nil {
		t.Fatalf("empty path must return nil: %+v", d)
	}
}
