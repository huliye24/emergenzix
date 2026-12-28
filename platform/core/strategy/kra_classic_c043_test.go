package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestC043LegacyInvalid(t *testing.T) {
	if !math.IsNaN(T900x356CalculatePEAD([]float64{0, 10})) || !math.IsNaN(T900x356CalculatePEAD(nil)) {
		t.Fatal("missing or invalid price fabricated zero drift")
	}
	if T900x356CalculatePEAD([]float64{100, 110}) != .1 {
		t.Fatal("legacy ordinal return")
	}
}
func c043Fixture() (C043Plan, []C043Row) {
	id := C043Identity{"SYNTHETIC_OFFLINE", "v1", "ABC", "ABC.X", "FINANCIAL_REPORTING_EQUITY", "sim", "src", "USD_TICKS", "EPS_CENTS", "IDX", "exp-v1"}
	s := C043EventPlan{"a", "Q1", "exp1", 20, 25, 30, 50}
	p := C043Plan{id, 10, 60, 10, []C043EventPlan{s}}
	ex := C043Expectation{id, "a", "Q1", "exp1", true, 9, 100}
	a := C043Announcement{id, "a", "Q1", "initial", 1, 21, 23, 120}
	prices := []C043PricePoint{{id, "a", 30, 30, 30, 100, 100, true, true}, {id, "a", 40, 40, 40, 99, 104, true, true}, {id, "a", 50, 50, 50, 110, 105, true, true}}
	return p, []C043Row{{"a", ex, []C043Announcement{a}, prices}}
}
func TestC043FrozenReference(t *testing.T) {
	p, r := c043Fixture()
	before := append([]C043PricePoint(nil), r[0].Prices...)
	q, e := C043FrozenPEAD(p, r)
	if e != nil || q.DriftKnown != 1 || q.PositiveSurprise != 1 || q.Results[0].Surprise != 20 || q.Results[0].AbnormalDrift != .05 || q.Results[0].MatchedPoints != 3 || !reflect.DeepEqual(before, r[0].Prices) {
		t.Fatal(q, e)
	}
	r[0].Prices[2].AssetPrice = 90
	q, e = C043FrozenPEAD(p, r)
	if e != nil || q.Results[0].AbnormalDrift != -.15 {
		t.Fatal(q, e)
	}
}
func TestC043LateRevisionNeverBackfills(t *testing.T) {
	p, r := c043Fixture()
	q, e := C043FrozenPEAD(p, r)
	if e != nil {
		t.Fatal(e)
	}
	orig := q.Results[0]
	rev := r[0].Announcements[0]
	rev.Revision = 2
	rev.ReleaseID = "updated"
	rev.PublishedAt = 40
	rev.AvailableAt = 41
	rev.Actual = -999999999999999
	r[0].Announcements = append(r[0].Announcements, rev)
	q, e = C043FrozenPEAD(p, r)
	want := orig
	want.LaterRevisionCount = 1
	if e != nil || q.Results[0] != want {
		t.Fatal(q, e)
	}
	r[0].Announcements = r[0].Announcements[1:]
	q, e = C043FrozenPEAD(p, r)
	if e != nil || q.DriftKnown != 0 || q.Results[0].AnnouncementKnown {
		t.Fatal(q, e)
	}
	p, r = c043Fixture()
	r[0].Announcements[0].AvailableAt = 26
	q, e = C043FrozenPEAD(p, r)
	if e != nil || q.DriftKnown != 0 || q.Results[0].AnnouncementKnown {
		t.Fatal(q, e)
	}
	p, r = c043Fixture()
	r[0].Expectation.AvailableAt = 11
	q, e = C043FrozenPEAD(p, r)
	if e != nil || q.Results[0].SurpriseKnown {
		t.Fatal(q, e)
	}
}
func TestC043MissingLateAndInvalid(t *testing.T) {
	p, r := c043Fixture()
	r[0].Prices[1].AssetAvailableAt = 61
	r[0].Prices[1].AssetPrice = -1
	q, e := C043FrozenPEAD(p, r)
	if e != nil || q.DriftKnown != 0 || q.Results[0].LatePoints != 1 || q.Results[0].MissingPoints != 1 {
		t.Fatal(q, e)
	}
	p, r = c043Fixture()
	r[0].Prices = r[0].Prices[:2]
	q, e = C043FrozenPEAD(p, r)
	if e != nil || q.DriftKnown != 0 || q.Results[0].MissingPoints != 1 {
		t.Fatal(q, e)
	}
	for _, f := range []func(*C043Plan, []C043Row){func(p *C043Plan, r []C043Row) { p.Identity.AssetClass = "CRYPTO" }, func(p *C043Plan, r []C043Row) { r[0].Prices[0].AssetPrice = 0 }, func(p *C043Plan, r []C043Row) { r[0].Prices[0].BenchmarkAvailableAt = 29 }, func(p *C043Plan, r []C043Row) { r[0].Prices[1] = r[0].Prices[0] }, func(p *C043Plan, r []C043Row) { r[0].Expectation.Identity.ExpectationVersion = "other" }, func(p *C043Plan, r []C043Row) { r[0].Announcements = append(r[0].Announcements, r[0].Announcements[0]) }, func(p *C043Plan, r []C043Row) { p.Events[0].WindowStart = 25 }} {
		p, r = c043Fixture()
		f(&p, r)
		if q, e = C043FrozenPEAD(p, r); e == nil || q.Status != "INVALID" {
			t.Fatal(q, e)
		}
	}
}

func TestC043LegacyOrdinalCases(t *testing.T) {
	for _, v := range []struct {
		prices []float64
		want   float64
	}{{[]float64{200, 180}, -.1}, {[]float64{50, 50, 50}, 0}, {[]float64{100, 110, 120}, .1}} {
		if got := T900x356CalculatePEAD(v.prices); got != v.want {
			t.Fatal(got, v.want)
		}
	}
	for _, v := range [][]float64{{100}, {math.NaN(), 1}, {1, math.Inf(1)}, {math.SmallestNonzeroFloat64, math.MaxFloat64}} {
		if got := T900x356CalculatePEAD(v); !math.IsNaN(got) {
			t.Fatal(got)
		}
	}
}
func TestC043FutureRevisionInvariantAndMissing(t *testing.T) {
	p, r := c043Fixture()
	q, e := C043FrozenPEAD(p, r)
	if e != nil {
		t.Fatal(e)
	}
	rev := r[0].Announcements[0]
	rev.Revision = 2
	rev.ReleaseID = "future"
	rev.PublishedAt = 61
	rev.AvailableAt = 62
	rev.Actual = math.MaxInt64
	r[0].Announcements = append(r[0].Announcements, rev)
	got, e := C043FrozenPEAD(p, r)
	if e != nil || !reflect.DeepEqual(q, got) {
		t.Fatal(q, got, e)
	}
	got, e = C043FrozenPEAD(p, nil)
	if e != nil || got.DriftKnown != 0 || got.MissingEvents != 1 || got.Results[0].MissingPoints != 3 {
		t.Fatal(got, e)
	}
	p, r = c043Fixture()
	r[0].Announcements[0].Actual = 99
	got, e = C043FrozenPEAD(p, r)
	if e != nil || got.NegativeSurprise != 1 || got.Results[0].Surprise != -1 {
		t.Fatal(got, e)
	}
}
func TestC043ReviewerRevisionChronology(t *testing.T) {
	p, r := c043Fixture()
	a := r[0].Announcements[0]
	b := a
	b.Revision = 2
	b.ReleaseID = "r2"
	b.PublishedAt = 45
	b.AvailableAt = 46
	c := a
	c.Revision = 3
	c.ReleaseID = "r3"
	c.PublishedAt = 35
	c.AvailableAt = 36
	r[0].Announcements = append(r[0].Announcements, b, c)
	if q, e := C043FrozenPEAD(p, r); e == nil || q.Status != "INVALID" {
		t.Fatal(q, e)
	}
}

func TestC043ReviewerRevisionDeliveryAndUniqueRelease(t *testing.T) {
	p, r := c043Fixture()
	a := r[0].Announcements[0]
	b := a
	b.Revision = 2
	b.ReleaseID = "r2"
	b.PublishedAt = 35
	b.AvailableAt = 59
	c := a
	c.Revision = 3
	c.ReleaseID = "r3"
	c.PublishedAt = 35
	c.AvailableAt = 37
	r[0].Announcements = []C043Announcement{c, a, b}
	q, e := C043FrozenPEAD(p, r)
	if e != nil || q.DriftKnown != 1 || q.Results[0].LaterRevisionCount != 2 || q.Results[0].Surprise != 20 {
		t.Fatal(q, e)
	}
	s := p.Events[0]
	s.ID = "b"
	s.Period = "Q2"
	s.ExpectationID = "exp2"
	p.Events = append(p.Events, s)
	second := C043Row{EventID: "b", Expectation: r[0].Expectation, Announcements: []C043Announcement{a}, Prices: append([]C043PricePoint(nil), r[0].Prices...)}
	second.Expectation.EventID = "b"
	second.Expectation.Period = "Q2"
	second.Expectation.ExpectationID = "exp2"
	second.Announcements[0].EventID = "b"
	second.Announcements[0].Period = "Q2"
	for j := range second.Prices {
		second.Prices[j].EventID = "b"
	}
	r = append(r, second)
	if q, e = C043FrozenPEAD(p, r); e == nil || q.Status != "INVALID" {
		t.Fatal(q, e)
	}
	r[1].Announcements[0].ReleaseID = "unique-b"
	if q, e = C043FrozenPEAD(p, r); e != nil || q.DriftKnown != 2 {
		t.Fatal(q, e)
	}
}
