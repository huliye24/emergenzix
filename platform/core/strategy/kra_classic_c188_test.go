package strategy

import (
	"reflect"
	"testing"
)

func c188Fixture(xs []int64) (C188Plan, []C188Bar) {
	id := C188Identity{"SYNTHETIC_OFFLINE", "s", "v1", "BTC", "INTEGER_PRICE_TICKS"}
	p := C188Plan{id, 0, 10, 10, 1, int64(len(xs)*10 + 1), 100, 110, 1, len(xs), 2, 2}
	r := []C188Bar{}
	for i, x := range xs {
		end := int64(i+1) * 10
		r = append(r, C188Bar{id, end, end, x, true})
	}
	return p, r
}
func TestC188SupportResistanceAndTrendSwitch(t *testing.T) {
	p, v := c188Fixture([]int64{105, 112, 113, 105, 98, 97})
	r, e := C188Audit(p, v)
	if e != nil || r.ResistanceFailed != 1 || r.SupportFailed != 1 || r.TrendSwitches != 1 || r.Rows[1].Trend != "RANGE" || r.Rows[2].Trend != "UP" || r.Rows[4].Trend != "UP" || r.Rows[5].Trend != "DOWN" {
		t.Fatal(r, e)
	}
}
func TestC188FalseBreakChop(t *testing.T) {
	p, v := c188Fixture([]int64{105, 112, 105, 98, 105, 111, 99})
	r, e := C188Audit(p, v)
	if e != nil || r.FalseUp != 1 || r.FalseDown != 1 || r.ChopRows != 3 || r.RangeRows != 5 || r.SupportFailed != 0 || r.ResistanceFailed != 0 || r.Rows[4].Trend != "CHOP" {
		t.Fatal(r, e)
	}
}
func TestC188GapAndNoBackdating(t *testing.T) {
	p, v := c188Fixture([]int64{105, 112, 113, 114, 115, 105})
	v[2].AvailableAt = 32
	v[2].Close = -1
	r, e := C188Audit(p, v)
	if e != nil || r.Unknown != 1 || r.FalseUp != 0 || r.Rows[2].Trend != "UNKNOWN" || r.Rows[3].Trend != "UNKNOWN" || r.Rows[4].Trend != "UP" || r.ResistanceFailed != 1 {
		t.Fatal(r, e)
	}
	v[2].Close = 999
	q, e := C188Audit(p, v)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
}
func TestC188InvalidAndImmutable(t *testing.T) {
	p, v := c188Fixture([]int64{105, 98, 97, 112, 113, 105})
	before := append([]C188Bar(nil), v...)
	r, e := C188Audit(p, v)
	if e != nil || !reflect.DeepEqual(before, v) {
		t.Fatal(r, e)
	}
	v[0], v[5] = v[5], v[0]
	q, e := C188Audit(p, v)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
	for _, f := range []func(*C188Plan, []C188Bar){func(p *C188Plan, v []C188Bar) { p.FrozenAt = 1 }, func(p *C188Plan, v []C188Bar) { v[0].AvailableAt = 9 }, func(p *C188Plan, v []C188Bar) {
		p.Identity.PriceUnit = "SECONDS"
		for i := range v {
			v[i].Identity = p.Identity
		}
	}, func(p *C188Plan, v []C188Bar) { v[1] = v[0] }, func(p *C188Plan, v []C188Bar) { v[0].Close = 0 }} {
		p, v = c188Fixture([]int64{105, 98, 97, 112, 113, 105})
		f(&p, v)
		if r, e = C188Audit(p, v); e == nil {
			t.Fatal(r)
		}
	}
}

func TestC188ReviewerFutureRowsInvisible(t *testing.T) {
	p, v := c188Fixture([]int64{105, 112, 113, 105, 98, 97})
	prefix := append([]C188Bar(nil), v[:5]...)
	r, e := C188Audit(p, prefix)
	if e != nil {
		t.Fatal(e)
	}
	dup := v[0]
	dup.AvailableAt = p.Cutoff + 1
	invalid := C188Bar{Identity: C188Identity{Scope: "WRONG"}, End: -1, AvailableAt: p.Cutoff + 2, Close: -99}
	for _, extra := range [][]C188Bar{{dup}, {invalid}, {dup, invalid}} {
		q, e := C188Audit(p, append(append([]C188Bar(nil), prefix...), extra...))
		if e != nil || !reflect.DeepEqual(q, r) {
			t.Error("future row changed historical result", q, e)
		}
	}
	v[5].AvailableAt = p.Cutoff + 1
	q, e := C188Audit(p, append(v, dup, invalid))
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Error("whole vs prefix", q, e)
	}
	dup.AvailableAt = p.Cutoff
	if q, e := C188Audit(p, append(prefix, dup)); e == nil {
		t.Fatal("visible duplicate accepted", q)
	}
	if q, e := C188Audit(p, make([]C188Bar, C188MaxRows+1)); e == nil {
		t.Fatal("input cap bypass", q)
	}
}
