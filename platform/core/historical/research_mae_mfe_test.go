package historical

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func maeMfeFixture() (MAEMFEPlan, []MAEMFEBar) {
	t := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	id := MAEMFEIdentity{"SYNTHETIC_OFFLINE", "v1", "BTC", "sim", "src", "ticks", "ref1"}
	p := MAEMFEPlan{Identity: id, Reference: 100, Direction: Long, ReferenceAt: t, ReferenceAvailableAt: t, FrozenAt: t, WindowStart: t.Add(time.Hour), WindowEnd: t.Add(4 * time.Hour), Cutoff: t.Add(5 * time.Hour), GridAnchor: t, Step: time.Hour}
	var r []MAEMFEBar
	for i, hi := range []float64{100.01, 100.02, 100.02} {
		at := p.WindowStart.Add(time.Duration(i) * p.Step)
		end := at.Add(p.Step)
		r = append(r, MAEMFEBar{id, at, end, end, true, 100, hi, 99.99, 100})
	}
	return p, r
}
func TestMAEMFEExactSmallAndTieMirror(t *testing.T) {
	p, r := maeMfeFixture()
	before := append([]MAEMFEBar(nil), r...)
	q, e := ComputeFrozenExcursions(p, r)
	if e != nil || q.Partial || !q.FullBarsComplete || q.Expected != 3 || q.Observed != 3 || q.Favourable.Value <= 0 || math.Abs(q.Favourable.Value-.0002) > 1e-15 || math.Abs(q.Adverse.Value-.0001) > 1e-15 || !q.Favourable.Time.Equal(r[1].CloseAt) || !q.Adverse.Time.Equal(r[0].CloseAt) || !reflect.DeepEqual(r, before) {
		t.Fatal(q, e)
	}
	p.Direction = Short
	a, e := ComputeFrozenExcursions(p, r)
	if e != nil || a.Favourable != q.Adverse || a.Adverse != q.Favourable {
		t.Fatal(a, e)
	}
	p, r = maeMfeFixture()
	for i := range r {
		r[i].Open = 101
		r[i].Close = 102
		r[i].High = 103
		r[i].Low = 101
	}
	q, e = ComputeFrozenExcursions(p, r)
	if e != nil || q.Adverse.Value != 0 || !q.Adverse.Known || !q.Adverse.Time.Equal(r[0].CloseAt) {
		t.Fatal(q, e)
	}
}
func TestMAEMFEGridMissingLateAndEdge(t *testing.T) {
	p, r := maeMfeFixture()
	r = r[1:]
	q, e := ComputeFrozenExcursions(p, r)
	if e != nil || !q.Partial || q.FullBarsComplete || q.Missing != 1 || q.Observed != 2 || q.Expected != 3 || q.Favourable.Count != 2 || q.Status != "PARTIAL_OBSERVED_EXTREMA_ONLY" {
		t.Fatal(q, e)
	}
	p, r = maeMfeFixture()
	r[1].AvailableAt = p.Cutoff.Add(time.Second)
	q, e = ComputeFrozenExcursions(p, r)
	if e != nil || q.Late != 1 || q.Observed != 2 || q.Missing != 0 || q.Partial == false || !q.Favourable.Time.Equal(r[2].CloseAt) {
		t.Fatal(q, e)
	}
	p, r = maeMfeFixture()
	r[1] = MAEMFEBar{Identity: p.Identity, OpenAt: r[1].OpenAt, CloseAt: r[1].CloseAt}
	q, e = ComputeFrozenExcursions(p, r)
	if e != nil || q.ExplicitUnknown != 1 || q.Observed != 2 || q.Missing != 0 {
		t.Fatal(q, e)
	}
	p, r = maeMfeFixture()
	p.WindowStart = p.WindowStart.Add(-30 * time.Minute)
	p.WindowEnd = p.WindowEnd.Add(20 * time.Minute)
	q, e = ComputeFrozenExcursions(p, r)
	if e != nil || !q.LeadingPartial || !q.TrailingPartial || !q.FullBarsComplete || !q.Partial || q.Expected != 3 {
		t.Fatal(q, e)
	}
	p, r = maeMfeFixture()
	p.WindowStart = p.ReferenceAt
	p.WindowEnd = p.ReferenceAt.Add(time.Hour)
	q, e = ComputeFrozenExcursions(p, nil)
	if e != nil || q.Expected != 0 || q.Status != "UNKNOWN_NO_FULL_BARS" || q.Favourable.Known {
		t.Fatal(q, e)
	}
	p, _ = maeMfeFixture()
	q, e = ComputeFrozenExcursions(p, nil)
	if e != nil || q.Expected != 3 || q.Missing != 3 || q.Favourable.Known || !q.Partial {
		t.Fatal(q, e)
	}
}
func TestMAEMFEInvalidAndOverflow(t *testing.T) {
	for name, f := range map[string]func(*MAEMFEPlan, []MAEMFEBar){"zero price": func(p *MAEMFEPlan, r []MAEMFEBar) { r[0].Low = 0 }, "bad OHLC": func(p *MAEMFEPlan, r []MAEMFEBar) { r[0].High = 99 }, "wrong instrument": func(p *MAEMFEPlan, r []MAEMFEBar) { r[0].Identity.Instrument = "other" }, "entry partial": func(p *MAEMFEPlan, r []MAEMFEBar) { r[0].OpenAt = r[0].OpenAt.Add(-time.Minute) }, "misaligned": func(p *MAEMFEPlan, r []MAEMFEBar) {
		r[0].OpenAt = r[0].OpenAt.Add(time.Minute)
		r[0].CloseAt = r[0].CloseAt.Add(time.Minute)
	}, "duplicate": func(p *MAEMFEPlan, r []MAEMFEBar) { r[1] = r[0] }, "early availability": func(p *MAEMFEPlan, r []MAEMFEBar) { r[0].AvailableAt = r[0].OpenAt }, "late reference": func(p *MAEMFEPlan, r []MAEMFEBar) { p.ReferenceAvailableAt = p.WindowStart.Add(time.Second) }, "zero ref": func(p *MAEMFEPlan, r []MAEMFEBar) { p.Reference = 0 }, "bad side": func(p *MAEMFEPlan, r []MAEMFEBar) { p.Direction = "flat" }, "NaN": func(p *MAEMFEPlan, r []MAEMFEBar) { r[0].High = math.NaN() }, "overflow": func(p *MAEMFEPlan, r []MAEMFEBar) {
		p.Reference = math.SmallestNonzeroFloat64
		r[0].High = math.MaxFloat64
	}, "out of window": func(p *MAEMFEPlan, r []MAEMFEBar) { r[2].OpenAt = p.WindowEnd; r[2].CloseAt = p.WindowEnd.Add(p.Step) }} {
		t.Run(name, func(t *testing.T) {
			p, r := maeMfeFixture()
			f(&p, r)
			q, e := ComputeFrozenExcursions(p, r)
			if e == nil || q != nil {
				t.Fatal(q, e)
			}
		})
	}
}
func TestMAEMFELegacyFailsClosed(t *testing.T) {
	p, r := maeMfeFixture()
	b := Bar{Time: r[0].CloseAt, Open: 100, High: 100.02, Low: 99.99, Close: 100}
	if q, e := ComputeExcursions(100, Long, []Bar{b}, ExcursionWindow{Start: p.WindowStart, Cutoff: p.Cutoff}); e == nil || q != nil {
		t.Fatal(q, e)
	}
}

func TestMAEMFEReviewerLatePayloadInvariant(t *testing.T) {
	p, r := maeMfeFixture()
	r[1].AvailableAt = p.Cutoff.Add(time.Second)
	expected, e := ComputeFrozenExcursions(p, r)
	if e != nil || expected == nil || expected.Late != 1 || !expected.Partial {
		t.Fatal(expected, e)
	}
	r[1].Open = math.NaN()
	r[1].High = math.Inf(1)
	r[1].Low = -1
	r[1].Close = math.Inf(-1)
	got, e := ComputeFrozenExcursions(p, r)
	if e != nil || !reflect.DeepEqual(expected, got) {
		t.Fatalf("future OHLC altered historical result: before=%+v after=%+v err=%v", expected, got, e)
	}
	r[1].AvailableAt = p.Cutoff
	if q, e := ComputeFrozenExcursions(p, r); e == nil || q != nil {
		t.Fatal("visible malformed OHLC not rejected", q, e)
	}
}
