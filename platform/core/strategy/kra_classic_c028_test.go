package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestT900x338LegacyUnsafe(t *testing.T) {
	for _, rows := range [][]T900x338TrendData{
		{{Period: "1h", Values: []float64{100, math.NaN()}}, {Period: "4h", Values: []float64{100, 110}}},
		{{Period: "1h", Values: []float64{100, 100}}, {Period: "4h", Values: []float64{110, 110}}},
		{{Period: "1h", Values: []float64{100, 110}}, {Period: "1h", Values: []float64{100, 120}}},
		{{Period: "unknown", Values: []float64{100, 110}}, {Period: "", Values: []float64{100, 120}}},
		{{Period: "1h", Values: []float64{100, 110}}, {Period: "4h", Values: []float64{100, 120}}},
	} {
		if T900x338ConsistentTrend(rows) {
			t.Errorf("untyped historical signal treated as confirmed: %v", rows)
		}
	}
}

func c028Fixture() (C182Plan, []C182Frame) {
	id := C182Identity{Scope: "SYNTHETIC", Dataset: "fixture", Version: "v1", Source: "synthetic", Instrument: "BTC", Venue: "SIM", PriceUnit: "INTEGER_PRICE_TICKS"}
	// Four decisions separated by 4h to avoid intentionally contradictory
	// copies of the same underlying slot.
	p := C182Plan{Identity: id, FrozenAt: 1, Cutoff: 6 * C182H4, Decisions: []int64{2 * C182H4, 3 * C182H4, 4 * C182H4, 5 * C182H4}}
	frames := []C182Frame{}
	for j, d := range p.Decisions {
		f := C182Frame{DecisionAt: d}
		for k, period := range []int64{C182H4, C182H1, C182M30} {
			end := d / period * period
			b := C182Bar{Identity: id, Period: period, Start: end - period, End: end, AvailableAt: end, Known: true, Open: 100, Close: 110}
			switch j {
			case 1:
				if k == 0 {
					b.Open = 120
				}
			case 2:
				b.Close = 100
			case 3:
				if k == 0 {
					continue
				}
			}
			f.Bars = append(f.Bars, b)
		}
		frames = append(frames, f)
	}
	return p, frames
}
func TestC028ReuseAndMatchedAblation(t *testing.T) {
	p, f := c028Fixture()
	r, e := C028AuditTrendConsensus(p, f)
	base, e2 := EvaluateC182(p, f)
	if e != nil || e2 != nil || !reflect.DeepEqual(r.Consensus, base) || r.BaselineKnown != 4 || r.BaselineLong != 3 || r.BaselineFlat != 1 || r.Matched != 3 || r.BothDirectionalAgree != 1 || r.ConsensusSuppressed != 1 || r.BothFlat != 1 || r.ConsensusUnknownBaselineKnown != 1 || r.Consensus.Unknown != 1 {
		t.Fatal(r, e, e2)
	}
	f[0], f[1] = f[1], f[0]
	q, e := C028AuditTrendConsensus(p, f)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
}
func TestC028LatestClosedAndActualAvailability(t *testing.T) {
	p, f := c028Fixture()
	// A malformed high-period future candle and late duplicate are both
	// invisible, even when inserted before a valid receipt.
	base, e := C028AuditTrendConsensus(p, f)
	if e != nil {
		t.Fatal(e)
	}
	a := f[0].Bars[0]
	a.AvailableAt = f[0].DecisionAt + 1
	a.Identity.Source = "bad"
	a.Open = -1
	b := a
	b.AvailableAt = 0
	b.End = f[0].DecisionAt + C182H4
	f[0].Bars = append([]C182Bar{a, b}, f[0].Bars...)
	q, e := C028AuditTrendConsensus(p, f)
	if e != nil || !reflect.DeepEqual(q, base) {
		t.Fatal(q, e)
	}
	p, f = c028Fixture()
	late := f[0].Bars[0]
	late.AvailableAt = f[0].DecisionAt + 1
	absent := append([]C182Frame(nil), f...)
	absent[0].Bars = append([]C182Bar(nil), f[0].Bars[1:]...)
	f[0].Bars[0] = late
	q, e = C028AuditTrendConsensus(p, f)
	z, e2 := C028AuditTrendConsensus(p, absent)
	if e != nil || e2 != nil || !reflect.DeepEqual(q, z) || q.Consensus.Rows[0].Direction != "UNKNOWN" || q.Consensus.Rows[0].Single30M != "LONG" {
		t.Fatal(q, z, e, e2)
	}
	// A frame containing only an unseen receipt must not increment Received.
	p, f = c028Fixture()
	x := f[3].Bars[0]
	x.AvailableAt = f[3].DecisionAt + 1
	base, e = C028AuditTrendConsensus(p, f[:3])
	if e != nil {
		t.Fatal(e)
	}
	q, e = C028AuditTrendConsensus(p, append(f[:3], C182Frame{DecisionAt: f[3].DecisionAt, Bars: []C182Bar{x}}))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Fatal(base, q, e)
	}
}
func TestC028VisibleRejectionAndNoMutation(t *testing.T) {
	p, f := c028Fixture()
	before := append([]C182Frame(nil), f...)
	for j := range before {
		before[j].Bars = append([]C182Bar(nil), f[j].Bars...)
	}
	if _, e := C028AuditTrendConsensus(p, f); e != nil || !reflect.DeepEqual(before, f) {
		t.Fatal(e)
	}
	for _, mut := range []func([]C182Frame){
		func(f []C182Frame) { f[0].Bars = append(f[0].Bars, f[0].Bars[0]) },
		func(f []C182Frame) { f[0].Bars[0].End -= C182H4; f[0].Bars[0].Start -= C182H4 },
		func(f []C182Frame) { f[0].Bars[0].Open = -1 },
		func(f []C182Frame) { f[0].Bars[0].AvailableAt = f[0].Bars[0].End - 1 },
		func(f []C182Frame) { f[0].Bars[0].Identity.Source = "wrong" },
	} {
		p, f := c028Fixture()
		mut(f)
		if r, e := C028AuditTrendConsensus(p, f); e == nil || len(r.Consensus.Rows) != 0 {
			t.Fatal(r, e)
		}
	}
	if r, e := C028AuditTrendConsensus(p, make([]C182Frame, C028MaxFrames+1)); e == nil || len(r.Consensus.Rows) != 0 {
		t.Fatal(r, e)
	}
	p, f = c028Fixture()
	f[0].Bars = make([]C182Bar, C028MaxBarsPerFrame+1)
	if r, e := C028AuditTrendConsensus(p, f); e == nil || len(r.Consensus.Rows) != 0 {
		t.Fatal(r, e)
	}
}

func TestC028SameEndCloseIdentity(t *testing.T) {
	p, f := c028Fixture()
	// Repair old fixture's impossible disagreement solely for this regression.
	f[1].Bars[0].Open = 120
	f[1].Bars[0].Close = 110
	f[0].Bars[1].Close = 111
	if r, e := C028AuditTrendConsensus(p, f); e == nil || len(r.Consensus.Rows) != 0 {
		t.Errorf("same instrument/venue/source and end has conflicting close: %+v", r)
	}
	p, f = c028Fixture()
	// Same end distributed across different decisions and different periods.
	d := p.Decisions[0]
	p.Decisions = []int64{d, d + C182M30}
	a := f[0].Bars[0]
	b := f[0].Bars[1]
	b.Close = 111
	if r, e := C028AuditTrendConsensus(p, []C182Frame{{DecisionAt: d, Bars: []C182Bar{a}}, {DecisionAt: d + C182M30, Bars: []C182Bar{b}}}); e == nil || len(r.Consensus.Rows) != 0 {
		t.Errorf("same end cross-decision conflict accepted: %+v", r)
	}
}

func TestC028SameEndInvisibleNotConflict(t *testing.T) {
	p, f := c028Fixture()
	base, e := C028AuditTrendConsensus(p, f)
	if e != nil {
		t.Fatal(e)
	}
	late := f[0].Bars[0]
	late.AvailableAt = f[0].DecisionAt + 1
	late.Close = 999
	f[0].Bars = append(f[0].Bars, late)
	got, e := C028AuditTrendConsensus(p, f)
	if e != nil || !reflect.DeepEqual(base, got) {
		t.Fatal(got, e)
	}
}
