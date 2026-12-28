package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func KRAC001c001Bars(last domain.Bar) []domain.Bar {
	bars := make([]domain.Bar, 8)
	for i := range bars {
		bars[i] = domain.Bar{Instrument: "BTC", Open: 100, High: 102, Low: 98, Close: 100}
	}
	bars = append(bars, last)
	return bars
}

func TestKRAC001KRAClassicC001BreakoutAndBaseline(t *testing.T) {
	k := &KRAC001KRAClassicC001{EntryLookback: 5, ExitLookback: 3, ATRPeriod: 3}
	up := KRAC001c001Bars(domain.Bar{Instrument: "BTC", Open: 103, High: 106, Low: 100, Close: 105})
	res, err := k.Analyze(up, "BTC")
	if err != nil || res.Side != "long" || !res.Breakout || res.Baseline != "long" {
		t.Fatalf("long breakout wrong: %+v err=%v", res, err)
	}
	if d := k.Evaluate(up, "BTC"); d == nil || d.Side != domain.Long {
		t.Fatalf("long decision wrong: %+v", d)
	}
	down := KRAC001c001Bars(domain.Bar{Instrument: "BTC", Open: 99, High: 100, Low: 94, Close: 95})
	res, err = k.Analyze(down, "BTC")
	if err != nil || res.Side != "short" || res.Baseline != "short" || res.Stop <= res.Entry {
		t.Fatalf("short breakout wrong: %+v err=%v", res, err)
	}
}

func TestKRAC001KRAClassicC001FalseBreakoutGapAndConflict(t *testing.T) {
	k := &KRAC001KRAClassicC001{EntryLookback: 5, ExitLookback: 3, ATRPeriod: 3}
	falseBar := KRAC001c001Bars(domain.Bar{Instrument: "BTC", Open: 101, High: 103, Low: 100, Close: 101})
	if d := k.Evaluate(falseBar, "BTC"); d != nil {
		t.Fatalf("false breakout must not signal: %+v", d)
	}
	gap := KRAC001c001Bars(domain.Bar{Instrument: "BTC", Open: 104, High: 107, Low: 103, Close: 106})
	if d := k.Evaluate(gap, "BTC"); d == nil || d.Side != domain.Long {
		t.Fatalf("gap breakout should signal: %+v", d)
	}
	conflict := KRAC001c001Bars(domain.Bar{Instrument: "BTC", Open: 100, High: 110, Low: 90, Close: 100})
	if d := k.Evaluate(conflict, "BTC"); d != nil {
		t.Fatalf("inside/conflicting bar must not signal: %+v", d)
	}
}

func TestKRAC001KRAClassicC001InvalidHistory(t *testing.T) {
	k := &KRAC001KRAClassicC001{EntryLookback: 5, ExitLookback: 3, ATRPeriod: 3}
	if _, err := k.Analyze(KRAC001c001Bars(domain.Bar{High: 106, Low: 100, Close: 105})[:5], "BTC"); err == nil {
		t.Fatal("insufficient history must reject")
	}
	bad := KRAC001c001Bars(domain.Bar{High: 106, Low: 100, Close: 105})
	bad[2].Close = -1
	if _, err := k.Analyze(bad, "BTC"); err == nil {
		t.Fatal("invalid history bar must reject")
	}
}
