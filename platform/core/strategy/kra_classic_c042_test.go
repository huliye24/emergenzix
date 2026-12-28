package strategy

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func kraC042Fixture() (KRAC042Plan, []KRAC042Observation) {
	t := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	p := KRAC042Plan{"BTC", "fixture", "v1", "USD", "cohort", "SYNTHETIC_HOLDOUT", t, t.Add(6 * time.Hour), time.Hour, 6}
	rows := []KRAC042Observation{}
	for i, tc := range []struct {
		side, action string
		mark         float64
	}{{"LONG", "DISPOSE", 110}, {"SHORT", "HOLD", 90}, {"LONG", "HOLD", 90}, {"SHORT", "DISPOSE", 110}, {"LONG", "HOLD", 100}, {"", "NO_POSITION", 0}} {
		at := t.Add(time.Duration(i) * time.Hour)
		r := KRAC042Observation{Instrument: p.Instrument, Source: p.Source, Version: p.Version, PriceUnit: p.PriceUnit, Cohort: p.Cohort, Split: p.Split, At: at, AvailableAt: at, Side: tc.side, Action: tc.action, Mark: tc.mark}
		if tc.side != "" {
			r.Basis = 100
			r.BasisAvailableAt = t
			r.MarkAvailableAt = at
		}
		rows = append(rows, r)
	}
	return p, rows
}
func TestKRAC042GrossDispositionCensus(t *testing.T) {
	p, r := kraC042Fixture()
	before := append([]KRAC042Observation(nil), r...)
	a := KRAC042Evaluate(p, r)
	if a.Status != "DESCRIPTIVE_SYNTHETIC_ONLY" || a.ActualVerified || a.Valid != 5 || a.NoPosition != 1 || a.Expected != 6 || a.Observed != 6 || a.Missing != 0 || a.Unknown != 0 || a.Winners.Opportunities != 2 || a.Losers.Opportunities != 2 || a.Flat.Opportunities != 1 || *a.Winners.DisposalFraction != .5 || *a.Losers.DisposalFraction != .5 || *a.DispositionGap != 0 || a.Economics == "" || !reflect.DeepEqual(before, r) {
		t.Fatal(a)
	}
	r[2].Action = "DISPOSE"
	b := KRAC042Evaluate(p, r)
	if *b.DispositionGap != -.5 {
		t.Fatal(b)
	}
	r[0], r[5] = r[5], r[0]
	if !reflect.DeepEqual(b, KRAC042Evaluate(p, r)) {
		t.Fatal("order dependence")
	}
}
func TestKRAC042MissingAndLate(t *testing.T) {
	p, r := kraC042Fixture()
	r[0].AvailableAt = p.Cutoff.Add(time.Hour)
	r[0].Mark = math.NaN()
	r[1].BasisAvailableAt = r[1].At.Add(time.Second)
	a := KRAC042Evaluate(p, r[:5])
	if a.Status != "UNKNOWN" || a.Missing != 1 || a.Unknown != 2 || a.Observed != 5 || a.DispositionGap != nil {
		t.Fatal(a)
	}
	a = KRAC042Evaluate(p, nil)
	if a.Missing != 6 || a.Winners.DisposalFraction != nil {
		t.Fatal(a)
	}
}
func TestKRAC042RejectMalformed(t *testing.T) {
	for _, mut := range []func(*KRAC042Plan, []KRAC042Observation){
		func(p *KRAC042Plan, r []KRAC042Observation) { r[0].Mark = math.Inf(1) },
		func(p *KRAC042Plan, r []KRAC042Observation) { r[0].PriceUnit = "EUR" },
		func(p *KRAC042Plan, r []KRAC042Observation) { r[0].AvailableAt = r[0].At.Add(-time.Second) },
		func(p *KRAC042Plan, r []KRAC042Observation) { r[1].At = r[0].At },
		func(p *KRAC042Plan, r []KRAC042Observation) { r[0].Basis = 0 },
		func(p *KRAC042Plan, r []KRAC042Observation) { r[5].Basis = 1 },
		func(p *KRAC042Plan, r []KRAC042Observation) { p.Expected = KRAC042MaxSlots + 1 },
	} {
		p, r := kraC042Fixture()
		mut(&p, r)
		if a := KRAC042Evaluate(p, r); a.Status != "INVALID" || a.DispositionGap != nil {
			t.Fatal(a)
		}
	}
}
func TestKRAC042UnboundFailsClosed(t *testing.T) {
	k := &T900x357KRAClassicC042{}
	if k.SellDecision(200, -100) || k.SellDecision(200, math.Inf(-1)) || k.SellDecision(200, 250) {
		t.Fatal("unbound sell decision")
	}
}

func TestKRAC042SeparateMarkAndActionReceipt(t *testing.T) {
	p, r := kraC042Fixture()
	r[0].AvailableAt = r[0].At.Add(time.Second) // actual action receipt later, but observed before cutoff
	baseline := KRAC042Evaluate(p, r)
	if baseline.Status != "DESCRIPTIVE_SYNTHETIC_ONLY" || baseline.Valid != 5 || baseline.Samples[0].Class != "GAIN" || !baseline.Samples[0].ActionAvailableAt.Equal(r[0].AvailableAt) || !baseline.Samples[0].MarkAvailableAt.Equal(r[0].At) {
		t.Fatal(baseline)
	}
	for _, mark := range []float64{90, 110, math.NaN()} {
		r[0].MarkAvailableAt = r[0].At.Add(time.Second)
		r[0].Mark = mark
		q := KRAC042Evaluate(p, r)
		if q.Status != "UNKNOWN" || q.Unknown != 1 || q.Valid != 4 || q.DispositionGap != nil || q.Winners.Opportunities != 1 || q.Losers.Opportunities != 2 {
			t.Fatal(q)
		}
	}
	r[0].MarkAvailableAt = time.Time{}
	if q := KRAC042Evaluate(p, r); q.Status != "UNKNOWN" || q.Unknown != 1 || q.Valid != 4 {
		t.Fatal(q)
	}
	r[0].Mark = 110
	r[0].MarkAvailableAt = r[0].At
	r[0].AvailableAt = p.Cutoff
	if q := KRAC042Evaluate(p, r); q.Status != "DESCRIPTIVE_SYNTHETIC_ONLY" || q.Valid != 5 {
		t.Fatal(q)
	}
	r[0].AvailableAt = p.Cutoff.Add(time.Second)
	if q := KRAC042Evaluate(p, r); q.Status != "UNKNOWN" || q.Unknown != 1 || q.Valid != 4 {
		t.Fatal(q)
	}
}
