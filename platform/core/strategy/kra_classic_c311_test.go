package strategy

import (
	"reflect"
	"testing"
)

func c311fixture() (C311Plan, []C311Mark) {
	id := C311Identity{"SYNTHETIC_OFFLINE", "D", "v1", "A", "marks", "INTEGER_PRICE_TICKS", "UTC-ms"}
	p := C311Plan{id, 0, 10, 10, 1, 61, 5000, 100, 6}
	v := []C311Mark{}
	for i, x := range []int64{100, 80, 60, 49, 1, 0} {
		e := int64(i+1) * 10
		v = append(v, C311Mark{id, e, e, x, true})
	}
	return p, v
}
func TestC311CumulativeCrashAndZero(t *testing.T) {
	p, v := c311fixture()
	q, e := C311Replay(p, v)
	if e != nil || q.Rejected != 3 || q.Rows[2].State != "NO_CRASH_OBSERVED_NOT_ADMISSION" || q.Rows[3].State != "REJECTED_CRASH" || q.PriorStepRejected != 2 || q.TradingPermitted {
		t.Fatal(q, e)
	}
}
func TestC311CrossInstrumentMustNotExit(t *testing.T) {
	p, v := c311fixture()
	v[1].Identity.Instrument = "B"
	if q, e := C311Replay(p, v); e == nil || len(q.Rows) != 0 {
		t.Fatal(q, e)
	}
}
func TestC311PITMissingAndSticky(t *testing.T) {
	p, v := c311fixture()
	q, e := C311Replay(p, v)
	if e != nil {
		t.Fatal(e)
	}
	late := v[2]
	late.AvailableAt = 32
	late.Identity.Instrument = "bad"
	r, e := C311Replay(p, append(v, late))
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(r, e)
	}
	p.Cutoff = 31
	r, e = C311Replay(p, v)
	want, e2 := C311Replay(p, v[:3])
	if e != nil || e2 != nil || !reflect.DeepEqual(r, want) || r.NotDue != 3 {
		t.Fatal(r, e, e2)
	}
	p, v = c311fixture()
	r, e = C311Replay(p, append(v[:1:1], v[2:]...))
	if e != nil || r.Rows[2].State != "UNKNOWN_NO_NEW_RISK" || r.Rows[3].State != "REJECTED_CRASH" {
		t.Fatal(r, e)
	}
	p, v = c311fixture()
	r, e = C311Replay(p, v[:4])
	if e != nil || r.Rows[4].State != "REJECTED_STICKY_MISSING" {
		t.Fatal(r, e)
	}
}
func TestC311ExactBoundaryAndInvalid(t *testing.T) {
	p, v := c311fixture()
	v[3].Price = 50
	q, e := C311Replay(p, v)
	if e != nil || q.Rows[3].State != "REJECTED_CRASH" {
		t.Fatal(q, e)
	}
	for _, mut := range []func(*C311Plan, []C311Mark){func(p *C311Plan, v []C311Mark) { v[0].Price = -1 }, func(p *C311Plan, v []C311Mark) { v[1] = v[0] }, func(p *C311Plan, v []C311Mark) { p.Identity.PriceUnit = "BAD" }, func(p *C311Plan, v []C311Mark) { v[0].AvailableAt = 9 }} {
		p, v = c311fixture()
		mut(&p, v)
		if q, e = C311Replay(p, v); e == nil {
			t.Fatal(q)
		}
	}
}

func TestC311UnknownPlaceholderIsNotReceipt(t *testing.T) {
	p, v := c311fixture()
	q, e := C311Replay(p, v)
	if e != nil {
		t.Fatal(e)
	}
	blank := v[2]
	blank.Known = false
	blank.AvailableAt = 0
	blank.Price = 0
	for _, rows := range [][]C311Mark{append([]C311Mark{blank}, v...), append(append([]C311Mark(nil), v...), blank)} {
		r, e := C311Replay(p, rows)
		if e != nil || !reflect.DeepEqual(q, r) {
			t.Fatal(r, e)
		}
	}
	missing := append(append([]C311Mark(nil), v[:2]...), v[3:]...)
	r, e := C311Replay(p, append(missing, blank))
	want, e2 := C311Replay(p, missing)
	if e != nil || e2 != nil || !reflect.DeepEqual(r, want) {
		t.Fatal(r, e, e2)
	}
	blank.Price = 1
	if _, e := C311Replay(p, append(v, blank)); e == nil {
		t.Fatal("malformed placeholder")
	}
	blank.Price = 0
	blank.Identity.Source = "bad"
	if _, e := C311Replay(p, append(v, blank)); e == nil {
		t.Fatal("foreign placeholder")
	}
	if _, e := C311Replay(p, append(v, v[2])); e == nil {
		t.Fatal("duplicate actual receipt")
	}
}
