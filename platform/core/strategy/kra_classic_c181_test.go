package strategy

import (
	"reflect"
	"testing"
)

func c181Fixture() (C181Plan, []C181Bar) {
	id := C181Identity{"SYNTHETIC_OFFLINE", "s", "v1", "BTC", "INTEGER_PRICE_TICKS"}
	p := C181Plan{id, 0, 10, 10, 1, 51, 5, 2}
	r := []C181Bar{}
	for i, x := range []int64{100, 101, 100, 101, 999} {
		end := int64(i+1) * 10
		r = append(r, C181Bar{id, end, end, x, x + 10 + int64(i*5), x - 10, x, true})
	}
	return p, r
}
func TestC181PastOnlyAndStability(t *testing.T) {
	p, v := c181Fixture()
	r, e := C181Compare(p, v)
	if e != nil || r.Expected != 3 || r.Known != 3 || r.StabilityPairs != 2 || r.CloseLessChanged != 2 || r.Rows[0].CloseSupport != 100 || r.Rows[0].CloseResistance != 101 || r.Rows[0].WickSupport != 90 || r.Rows[0].WickResistance != 116 {
		t.Fatal(r, e)
	}
	v[4].Close = -999
	q, e := C181Compare(p, v)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal("current last bar changed past levels", q, e)
	}
}
func TestC181LateHistoryAndInvalid(t *testing.T) {
	p, v := c181Fixture()
	v[1].AvailableAt = 32
	r, e := C181Compare(p, v)
	if e != nil || r.Rows[0].Known || !r.Rows[1].Known || r.Rows[1].StabilityKnown || r.StabilityPairs != 1 {
		t.Fatal(r, e)
	}
	p, v = c181Fixture()
	v[0].Close = 0
	if r, e = C181Compare(p, v); e == nil {
		t.Fatal(r)
	}
	p, v = c181Fixture()
	v[1] = v[0]
	if r, e = C181Compare(p, v); e == nil {
		t.Fatal(r)
	}
	p, v = c181Fixture()
	p.FrozenAt = 1
	if r, e = C181Compare(p, v); e == nil {
		t.Fatal(r)
	}
	p, v = c181Fixture()
	p.Identity.PriceUnit = "SECONDS"
	for i := range v {
		v[i].Identity = p.Identity
	}
	if r, e = C181Compare(p, v); e == nil {
		t.Fatal(r)
	}
}
func TestC181ReferenceAndNoAlias(t *testing.T) {
	p, v := c181Fixture()
	before := append([]C181Bar(nil), v...)
	r, e := C181Compare(p, v)
	if e != nil || !reflect.DeepEqual(v, before) {
		t.Fatal(r, e)
	}
	for i, q := range r.Rows {
		a, b := v[i], v[i+1]
		lo, hi := a.Close, b.Close
		if lo > hi {
			lo, hi = hi, lo
		}
		wl, wh := a.Low, a.High
		if b.Low < wl {
			wl = b.Low
		}
		if b.High > wh {
			wh = b.High
		}
		if q.CloseSupport != lo || q.CloseResistance != hi || q.WickSupport != wl || q.WickResistance != wh {
			t.Fatal(q)
		}
	}
	reversed := append([]C181Bar(nil), v...)
	for a, b := 0, len(reversed)-1; a < b; a, b = a+1, b-1 {
		reversed[a], reversed[b] = reversed[b], reversed[a]
	}
	q, e := C181Compare(p, reversed)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
}
