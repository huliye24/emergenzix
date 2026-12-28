package historical

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func TestKHSEx679EqualCutoffTwoHours(t *testing.T) {
	c := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	b := Bar{Time: c, Open: 1, High: 2, Low: 1, Close: 2, Volume: 1}
	got, e := AsOfJoin([]Bar{b}, c, 2*time.Hour)
	if e != nil || !got.Time.Equal(c) {
		t.Fatal(got, e)
	}
}

func KHSEx679Fixture() (KHSEx679Query, []KHSEx679Observation) {
	c := time.Date(2025, 1, 2, 4, 0, 0, 0, time.UTC)
	q := KHSEx679Query{ID: "q", Instrument: "BTC", Feature: "close", Source: "synthetic", SchemaSHA: KHSEx679Hash("schema"), Unit: "USD", Kind: "BAR", Resolution: 4 * time.Hour, MaxAge: 8 * time.Hour, Cutoff: c}
	q.ExpectedSHA = KHSEx679QuerySHA(q)
	old := KHSEx679Observation{ID: "old", Instrument: q.Instrument, Feature: q.Feature, Source: q.Source, SchemaSHA: q.SchemaSHA, Unit: q.Unit, Kind: q.Kind, EvidenceSHA: KHSEx679Hash("old"), EventAt: c.Add(-8 * time.Hour), CloseAt: c.Add(-4 * time.Hour), AvailableAt: c.Add(-3 * time.Hour), Value: 10, Known: true}
	latest := old
	latest.ID = "latest"
	latest.EventAt = c.Add(-4 * time.Hour)
	latest.CloseAt = c
	latest.AvailableAt = c
	latest.Value = 11
	return q, []KHSEx679Observation{old, latest}
}
func TestKHSEx679ActualArrivalAndEqual(t *testing.T) {
	q, x := KHSEx679Fixture()
	r, e := KHSEx679Join([]KHSEx679Query{q}, x)
	if e != nil || len(r) != 1 || r[0].Status != "OK" || r[0].Observation.ID != "latest" {
		t.Fatal(r, e)
	}
	x[1].AvailableAt = q.Cutoff.Add(time.Second)
	r, e = KHSEx679Join([]KHSEx679Query{q}, x)
	if e != nil || r[0].Observation.ID != "old" {
		t.Fatal(r, e)
	}
	x[1].Value = math.NaN()
	s, e := KHSEx679Join([]KHSEx679Query{q}, x)
	if e != nil || !reflect.DeepEqual(r, s) {
		t.Fatal(s, e)
	}
	q.MaxAge = time.Hour
	q.ExpectedSHA = KHSEx679QuerySHA(q)
	r, e = KHSEx679Join([]KHSEx679Query{q}, x)
	if e != nil || r[0].Status != "UNKNOWN" || r[0].Observation.ID != "" {
		t.Fatal(r, e)
	}
}
func TestKHSEx679DailyCloseNoSubstitution(t *testing.T) {
	q, x := KHSEx679Fixture()
	q.Resolution = 24 * time.Hour
	q.Feature = "daily"
	q.ExpectedSHA = KHSEx679QuerySHA(q)
	day := x[0]
	day.ID = "day"
	day.Feature = q.Feature
	day.EventAt = time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
	day.CloseAt = day.EventAt.Add(24 * time.Hour)
	day.AvailableAt = day.CloseAt
	r, e := KHSEx679Join([]KHSEx679Query{q}, []KHSEx679Observation{day})
	if e != nil || r[0].Status != "UNKNOWN" {
		t.Fatal(r, e)
	}
	q, x = KHSEx679Fixture()
	eth := q
	eth.ID = "eth"
	eth.Instrument = "ETH"
	eth.ExpectedSHA = KHSEx679QuerySHA(eth)
	r, e = KHSEx679Join([]KHSEx679Query{q, eth}, x)
	if e != nil || len(r) != 2 || r[0].Status != "OK" || r[1].Status != "UNKNOWN" {
		t.Fatal(r, e)
	}
}
func TestKHSEx679UnknownNoForwardFill(t *testing.T) {
	q, x := KHSEx679Fixture()
	x[1].Known = false
	x[1].Value = 0
	x[1].EvidenceSHA = ""
	r, e := KHSEx679Join([]KHSEx679Query{q}, x)
	if e != nil || r[0].Status != "UNKNOWN" || r[0].Observation.ID != "" {
		t.Fatal(r, e)
	}
}
func TestKHSEx679InvalidAndDeterministic(t *testing.T) {
	q, x := KHSEx679Fixture()
	a, e := KHSEx679Join([]KHSEx679Query{q}, x)
	if e != nil {
		t.Fatal(e)
	}
	x[0], x[1] = x[1], x[0]
	b, e := KHSEx679Join([]KHSEx679Query{q}, x)
	if e != nil || !reflect.DeepEqual(a, b) || x[0].ID != "latest" {
		t.Fatal(b, e)
	}
	for _, f := range []func(*KHSEx679Observation){
		func(r *KHSEx679Observation) { r.Unit = "BTC" },
		func(r *KHSEx679Observation) { r.Value = math.NaN() },
		func(r *KHSEx679Observation) { r.EventAt = r.EventAt.Add(time.Minute) },
		func(r *KHSEx679Observation) { r.AvailableAt = r.CloseAt.Add(-time.Second) },
		func(r *KHSEx679Observation) { r.CloseAt = r.CloseAt.In(time.FixedZone("offset", 3600)) },
	} {
		q, x := KHSEx679Fixture()
		f(&x[0])
		if r, e := KHSEx679Join([]KHSEx679Query{q}, x); e == nil || r != nil {
			t.Fatal(r, e)
		}
	}
	q, x = KHSEx679Fixture()
	x[0] = x[1]
	if r, e := KHSEx679Join([]KHSEx679Query{q}, x); e == nil || r != nil {
		t.Fatal(r, e)
	}
	q, x = KHSEx679Fixture()
	q.MaxAge = time.Minute
	if r, e := KHSEx679Join([]KHSEx679Query{q}, x); e == nil || r != nil {
		t.Fatal(r, e)
	}
	if r, e := KHSEx679Join(make([]KHSEx679Query, KHSEx679MaxQueries+1), nil); e == nil || r != nil {
		t.Fatal(r, e)
	}
}
func TestKHSEx679DerivativeExactEvent(t *testing.T) {
	q, x := KHSEx679Fixture()
	q.Kind = "DERIVATIVE"
	q.Resolution = 0
	q.Unit = "fraction"
	q.ExpectedSHA = KHSEx679QuerySHA(q)
	for i := range x {
		x[i].Kind = q.Kind
		x[i].Unit = q.Unit
		x[i].EventAt = x[i].CloseAt
	}
	r, e := KHSEx679Join([]KHSEx679Query{q}, x)
	if e != nil || r[0].Status != "OK" || r[0].Observation.ID != "latest" {
		t.Fatal(r, e)
	}
}
