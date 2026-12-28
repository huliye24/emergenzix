package strategy

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func TestT900x327KraClassicC014_NoBreakout(t *testing.T) {
	s := T900x327NewKraClassicC014(3, 5.0)
	bars := []T900x327Bar{
		{Time: time.Unix(0, 0), Open: 100, High: 105, Low: 95, Close: 100},
		{Time: time.Unix(60, 0), Open: 100, High: 106, Low: 94, Close: 104},
		{Time: time.Unix(120, 0), Open: 104, High: 107, Low: 93, Close: 106},
		{Time: time.Unix(180, 0), Open: 106, High: 108, Low: 92, Close: 107},
	}
	if s.BreakoutSignal(bars) {
		t.Fatalf("expected no breakout")
	}
}

func TestT900x327KraClassicC014_AboveBreakout(t *testing.T) {
	s := T900x327NewKraClassicC014(3, 5.0)
	bars := []T900x327Bar{
		{Time: time.Unix(0, 0), Open: 100, High: 105, Low: 95, Close: 100},
		{Time: time.Unix(60, 0), Open: 100, High: 106, Low: 94, Close: 104},
		{Time: time.Unix(120, 0), Open: 104, High: 107, Low: 93, Close: 106},
		// Breakout above: close > maxHigh + Gap (107+5=112)
		{Time: time.Unix(180, 0), Open: 106, High: 112, Low: 92, Close: 112},
	}
	if !s.BreakoutSignal(bars) {
		t.Fatalf("expected breakout above")
	}
}

func TestT900x327KraClassicC014_BelowBreakout(t *testing.T) {
	s := T900x327NewKraClassicC014(3, 5.0)
	bars := []T900x327Bar{
		{Time: time.Unix(0, 0), Open: 100, High: 105, Low: 95, Close: 100},
		{Time: time.Unix(60, 0), Open: 100, High: 106, Low: 94, Close: 104},
		{Time: time.Unix(120, 0), Open: 104, High: 107, Low: 93, Close: 106},
		// Breakout below: close < minLow - Gap (93-5=88)
		{Time: time.Unix(180, 0), Open: 104, High: 107, Low: 80, Close: 80},
	}
	if !s.BreakoutSignal(bars) {
		t.Fatalf("expected breakout below")
	}
}

func TestC014RegressionOpeningRangeIsNotRolling(t *testing.T) {
	start := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	bars := []T900x327Bar{
		{start, 100, 105, 95, 100},
		{start.Add(time.Minute), 100, 106, 94, 104},
		{start.Add(2 * time.Minute), 104, 120, 100, 115},
		{start.Add(3 * time.Minute), 115, 116, 109, 112},
	}
	if !T900x327NewKraClassicC014(2, 5).BreakoutSignal(bars) {
		t.Fatal("fixed opening high 106 plus gap 5 is broken at close 112; rolling high 120 incorrectly hides it")
	}
	// A new UTC session has no complete opening range yet.
	bars = append(bars, T900x327Bar{start.Add(24 * time.Hour), 140, 145, 139, 144})
	if T900x327NewKraClassicC014(2, 5).BreakoutSignal(bars) {
		t.Fatal("first bar of new session must not use prior session opening range")
	}
}

func TestC014UTCGapCostAndAvailability(t *testing.T) {
	s := T900x327NewKraClassicC014(2, 2)
	open := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	mk := func(i int, o, h, l, c float64) T900x327TimedBar {
		p := open.Add(time.Duration(i) * time.Minute)
		return T900x327TimedBar{T900x327Bar{p, o, h, l, c}, p.Add(time.Minute)}
	}
	rows := []T900x327TimedBar{mk(0, 100, 105, 95, 102), mk(1, 102, 106, 94, 104), mk(2, 110, 112, 109, 110)}
	before := append([]T900x327TimedBar(nil), rows...)
	decision := open.Add(3 * time.Minute)
	r, e := s.Evaluate(rows, time.Minute, decision)
	if e != nil || !r.Defined || r.Direction != 1 || r.RangeHigh != 106 || r.RangeLow != 94 || !r.GapDefined || math.Abs(r.OpenGapBPS-(6.0/104*10000)) > 1e-10 || r.ObservedOpening != 2 || !reflect.DeepEqual(before, rows) {
		t.Fatalf("%+v %v", r, e)
	}
	entry := T900x327Mark{100, decision.Add(time.Minute), decision.Add(time.Minute)}
	exit := T900x327Mark{101, decision.Add(2 * time.Minute), decision.Add(2 * time.Minute)}
	cost, e := T900x327HypotheticalCost(r, entry, exit, 150, exit.AvailableAt)
	if e != nil || !cost.Defined || cost.GrossBPS != 100 || cost.NetBPS != -50 {
		t.Fatalf("%+v %v", cost, e)
	}
	r.Direction = -1
	cost, e = T900x327HypotheticalCost(r, entry, exit, 150, exit.AvailableAt)
	if e != nil || !cost.Defined || cost.GrossBPS != -100 || cost.NetBPS != -250 {
		t.Fatalf("%+v %v", cost, e)
	}
	if _, e = T900x327HypotheticalCost(r, entry, exit, 150, entry.AvailableAt); e == nil {
		t.Fatal("future mark accepted")
	}
	rows[2].AvailableAt = decision.Add(time.Second)
	if _, e = s.Evaluate(rows, time.Minute, decision); e == nil {
		t.Fatal("future OHLC accepted")
	}
	rows = before
	if rr, e := s.Evaluate(rows[1:], time.Minute, decision); e != nil || rr.Defined {
		t.Fatalf("missing start %+v %v", rr, e)
	}
	if rr, e := s.Evaluate(rows, time.Minute, decision.Add(time.Minute)); e != nil || rr.Defined {
		t.Fatalf("stale %+v %v", rr, e)
	}
}
func TestC014ValidationAndBoundary(t *testing.T) {
	open := time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)
	b := func(i int, p float64) T900x327TimedBar {
		q := open.Add(time.Duration(i) * time.Minute)
		return T900x327TimedBar{T900x327Bar{q, p, p, p, p}, q.Add(time.Minute)}
	}
	rows := []T900x327TimedBar{b(0, 100), b(1, 100), b(2, 100)}
	d := open.Add(3 * time.Minute)
	s := T900x327NewKraClassicC014(2, 0)
	r, e := s.Evaluate(rows, time.Minute, d)
	if e != nil || !r.Defined || r.Direction != 0 {
		t.Fatalf("touch is not breakout %+v %v", r, e)
	}
	for _, gap := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, e = T900x327NewKraClassicC014(2, gap).Evaluate(rows, time.Minute, d); e == nil {
			t.Fatal("bad gap accepted")
		}
	}
	for _, slot := range []time.Duration{0, -1, 7 * time.Minute} {
		if _, e = s.Evaluate(rows, slot, d); e == nil {
			t.Fatal("bad slot accepted")
		}
	}
	if _, e = s.Evaluate([]T900x327TimedBar{rows[0], rows[0], rows[2]}, time.Minute, d); e == nil {
		t.Fatal("duplicate bar accepted")
	}
	bad := rows[1]
	bad.Bar.Close = math.NaN()
	if _, e = s.Evaluate([]T900x327TimedBar{rows[0], bad, rows[2]}, time.Minute, d); e == nil {
		t.Fatal("nonfinite accepted")
	}
	bad = rows[1]
	bad.Bar.High = 99
	if _, e = s.Evaluate([]T900x327TimedBar{rows[0], bad, rows[2]}, time.Minute, d); e == nil {
		t.Fatal("bad envelope accepted")
	}
}
