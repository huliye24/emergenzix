package strategy

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func kraC054Fixture() (KRAC054Plan, []KRAC054Input) {
	t := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	p := KRAC054Plan{"BTC", "fixture", "v1", "USD", "cohort", "SYNTHETIC_HOLDOUT", t, t.Add(4 * time.Hour), time.Hour, 5}
	bars := [5][4]float64{{100, 110, 90, 100}, {10, 12, 9, 11}, {12, 30, 11, 12}, {12, 12, 11, 11}, {11, 11, 11, 11}}
	var r []KRAC054Input
	for i, b := range bars {
		at := t.Add(time.Duration(i) * time.Hour)
		r = append(r, KRAC054Input{p.Instrument, p.Source, p.Version, p.PriceUnit, p.Cohort, p.Split, T900x369Candle{at, b[0], b[1], b[2], b[3]}, at})
	}
	return p, r
}
func TestKRAC054EnvelopeAndCausalSignals(t *testing.T) {
	p, r := kraC054Fixture()
	before := append([]KRAC054Input(nil), r...)
	a := KRAC054Evaluate(p, r)
	if a.Status != "DESCRIPTIVE_SYNTHETIC_ONLY" || a.ActualVerified || a.Observed != 5 || a.Paired != 4 || a.Agree+a.Disagree != 4 || a.UnknownComparisons != 0 || a.Points[0].Agreement != "UNKNOWN" || a.Points[1].Smoothed.Open != 100 || a.Points[1].Smoothed.High != 100 || a.Points[1].Smoothed.Low != 9 || a.Points[1].Smoothed.Close != 10.5 || a.Points[1].Raw.Close != 11 || a.Points[1].Execution != "NO_EXECUTION" || !reflect.DeepEqual(before, r) {
		t.Fatal(a)
	}
	// independent integer fixture reference for each recurrence and envelope
	open, close := 100.0, 100.0
	for i, row := range r {
		b := row.Candle
		if i > 0 {
			open = (open + close) / 2
		}
		close = (b.Open + b.High + b.Low + b.Close) / 4
		hi, lo := b.High, b.Low
		if open > hi {
			hi = open
		}
		if close > hi {
			hi = close
		}
		if open < lo {
			lo = open
		}
		if close < lo {
			lo = close
		}
		if got := a.Points[i].Smoothed; got.Open != open || got.Close != close || got.High != hi || got.Low != lo {
			t.Fatal(i, got)
		}
	}
	r[0], r[4] = r[4], r[0]
	if !reflect.DeepEqual(a, KRAC054Evaluate(p, r)) {
		t.Fatal("order dependence")
	}
	r[0].Candle.Close = 10
	r[0].Candle.Low = 10
	b := KRAC054Evaluate(p, r)
	if !reflect.DeepEqual(a.Points[:4], b.Points[:4]) {
		t.Fatal("future changed earlier")
	}
}
func TestKRAC054MissingAndLate(t *testing.T) {
	p, r := kraC054Fixture()
	r[1].AvailableAt = r[1].Candle.Time.Add(time.Second)
	r[1].Candle.Close = math.NaN()
	a := KRAC054Evaluate(p, append(r[:2:2], r[3:]...))
	if a.Status != "UNKNOWN" || a.Missing != 1 || a.Late != 1 || a.RawKnown != 3 || a.SmoothedKnown != 1 || a.Paired != 0 || a.UnknownComparisons != 4 || a.Points[4].RawDirection != "FLAT" || a.Points[4].Smoothed != nil {
		t.Fatal(a)
	}
}
func TestKRAC054Invalid(t *testing.T) {
	for _, mut := range []func(*KRAC054Plan, []KRAC054Input){
		func(p *KRAC054Plan, r []KRAC054Input) { r[0].Candle.High = math.Inf(1) },
		func(p *KRAC054Plan, r []KRAC054Input) { r[0].Candle.High = 1 },
		func(p *KRAC054Plan, r []KRAC054Input) { r[1].AvailableAt = r[0].AvailableAt },
		func(p *KRAC054Plan, r []KRAC054Input) { r[1] = r[0] },
		func(p *KRAC054Plan, r []KRAC054Input) { r[0].Version = "v2" },
		func(p *KRAC054Plan, r []KRAC054Input) { p.Expected = KRAC054MaxBars + 1 },
	} {
		p, r := kraC054Fixture()
		mut(&p, r)
		if a := KRAC054Evaluate(p, r); a.Status != "INVALID" || a.Paired != 0 {
			t.Fatal(a)
		}
	}
}
func TestKRAC054LegacyEnvelope(t *testing.T) {
	p, r := kraC054Fixture()
	_ = p
	a, b := r[0].Candle, r[1].Candle
	raw := []T900x369Candle{a, b}
	h := T900x369HeikinAshiCalculator(raw)
	if len(h) != 2 || h[1].High != 100 || h[1].Low != 9 {
		t.Fatal(h)
	}
	if len(T900x369HeikinAshiCalculator([]T900x369Candle{b, a})) != 0 {
		t.Fatal("reverse sequence")
	}
	if v := T900x369CompareSignals(raw, h); len(v) != 2 || !v[1] {
		t.Fatal(v)
	}
	h[1].Close = 11
	if v := T900x369CompareSignals(raw, h); v != nil {
		t.Fatal(v)
	}
}
