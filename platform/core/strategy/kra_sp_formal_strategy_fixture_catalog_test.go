package strategy

import (
	"math"
	"reflect"
	"testing"
)

func kRASP06Fixture(n int, values map[string][]int64) (KRASP06Plan, []KRASP06Observation) {
	s := KRASP06Catalog()[n]
	p := KRASP06Plan{"SYNTHETIC_PERPETUAL", s.ID, "BTC-PERP", "SIM", "synthetic", "v1", "UTC_UNIX_MS", 10, 100, 10, 101}
	rows := []KRASP06Observation{}
	first := p.LastEnd - int64(s.WindowSlots-1)*p.StepMillis
	for _, f := range s.Features {
		for j, v := range values[f] {
			at := first + int64(j)*p.StepMillis
			rows = append(rows, KRASP06Observation{p.Instrument, p.Venue, p.Source, p.Version, p.TimeUnit, f, at, at, true, v})
		}
	}
	return p, rows
}
func TestKRASP06HandOracles(t *testing.T) {
	for _, tc := range []struct {
		n    int
		v    map[string][]int64
		want float64
	}{
		{0, map[string][]int64{"CLOSE_TICKS": {100, 110}}, math.Log(1.1)},
		{1, map[string][]int64{"CLOSE_TICKS": {100, 101, 102, 103}}, 2 / math.Sqrt(2.0/3)},
		{2, map[string][]int64{"FUNDING_PPM": {100, 200, 300}, "MARK_TICKS": {101, 100, 99}, "INDEX_TICKS": {100, 100, 100}}, .0002 / math.Sqrt((.0001+.0001)/3)},
	} {
		p, r := kRASP06Fixture(tc.n, tc.v)
		before := append([]KRASP06Observation(nil), r...)
		q, e := KRASP06Evaluate(p, r)
		if e != nil || !q.ValueKnown || math.Abs(q.Value-tc.want) > 1e-12 || q.ActualVerified || q.TradingPermitted || q.Decision != "ABSTAIN" || !reflect.DeepEqual(r, before) {
			t.Fatal(tc, q, e)
		}
	}
}
func TestKRASP06UnknownDomainsAndCutoff(t *testing.T) {
	for _, tc := range []struct {
		n int
		v map[string][]int64
	}{
		{0, map[string][]int64{"CLOSE_TICKS": {100}}},
		{1, map[string][]int64{"CLOSE_TICKS": {100, 100, 100, 101}}},
		{2, map[string][]int64{"FUNDING_PPM": {1, 2}, "MARK_TICKS": {101, 100, 99}, "INDEX_TICKS": {100, 100, 100}}},
		{2, map[string][]int64{"FUNDING_PPM": {1, 2, 3}, "MARK_TICKS": {101, 202, 303}, "INDEX_TICKS": {100, 200, 300}}},
	} {
		p, r := kRASP06Fixture(tc.n, tc.v)
		q, e := KRASP06Evaluate(p, r)
		if e != nil || q.ValueKnown || q.Decision != "ABSTAIN" {
			t.Fatal(q, e)
		}
	}
	p, r := kRASP06Fixture(0, map[string][]int64{"CLOSE_TICKS": {100, 110}})
	q, e := KRASP06Evaluate(p, r[:1])
	if e != nil {
		t.Fatal(e)
	}
	r[1].AvailableAt = p.DecisionAt + 1
	r[1].Value = -1
	r[1].Source = "wrong"
	z, e := KRASP06Evaluate(p, r)
	if e != nil || !reflect.DeepEqual(q, z) {
		t.Fatal(q, z, e)
	}
}
func TestKRASP06CatalogAndInvalid(t *testing.T) {
	a := KRASP06Catalog()
	if len(a) != 3 || a[0].ID == a[1].ID || a[1].ID == a[2].ID || a[0].ID == a[2].ID {
		t.Fatal(a)
	}
	a[0].Features[0] = "MUTATED"
	if KRASP06Catalog()[0].Features[0] != "CLOSE_TICKS" {
		t.Fatal("alias")
	}
	for _, mut := range []func(*KRASP06Plan, []KRASP06Observation){
		func(p *KRASP06Plan, r []KRASP06Observation) { r[1].Value = -1 },
		func(p *KRASP06Plan, r []KRASP06Observation) { r[1].AvailableAt = r[1].End - 1 },
		func(p *KRASP06Plan, r []KRASP06Observation) { r[1].Feature = "QUOTE_VALUE" },
		func(p *KRASP06Plan, r []KRASP06Observation) { r[1] = r[0] },
		func(p *KRASP06Plan, r []KRASP06Observation) { p.TimeUnit = "seconds" },
		func(p *KRASP06Plan, r []KRASP06Observation) { p.DecisionAt = p.LastEnd + p.StepMillis },
	} {
		p, r := kRASP06Fixture(0, map[string][]int64{"CLOSE_TICKS": {100, 110}})
		mut(&p, r)
		if q, e := KRASP06Evaluate(p, r); e == nil || q.ValueKnown {
			t.Fatal(q, e)
		}
	}
}
