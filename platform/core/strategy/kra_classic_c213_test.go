package strategy

import (
	"reflect"
	"testing"
)

func c213fixture() (C213Plan, []C213Trade, C213Mark) {
	id := C213Identity{"SYNTHETIC_OFFLINE", "D", "V", "A", "venue", "source", "QUOTE_ATOMS_PER_LOT", "LOTS", "QUOTE_ATOMS", "UTC-ms"}
	p := C213Plan{id, 1, 10, 10, 1, 41, 100, 5, 3, 1, 3, "BUY"}
	v := []C213Trade{{id, 10, 10, 100, 2, true, "SELL"}, {id, 20, 20, 99, 100, true, "SELL"}, {id, 30, 30, 100, 4, true, "SELL"}}
	return p, v, C213Mark{id, 40, 40, 90, true}
}
func TestC213QueuePartialAndAdverse(t *testing.T) {
	p, v, m := c213fixture()
	q, e := C213Audit(p, v, m)
	if e != nil || !q.FillKnown || q.Filled != 3 || q.Remaining != 2 || q.AheadRemaining != 0 || !q.AdverseSelection || q.NetMark != -33 || q.TradingPermitted {
		t.Fatal(q, e)
	}
	v[2].Lots = 1
	q, e = C213Audit(p, v, m)
	if e != nil || q.Status != "SYNTHETIC_NO_FILL" || q.MarkKnown {
		t.Fatal(q, e)
	}
	p, v, m = c213fixture()
	p.Side = "SELL"
	for i := range v {
		v[i].Aggressor = "BUY"
	}
	m.Price = 110
	q, e = C213Audit(p, v, m)
	if e != nil || q.NetMark != -33 || !q.AdverseSelection {
		t.Fatal(q, e)
	}
}
func TestC213UnknownAndPIT(t *testing.T) {
	p, v, m := c213fixture()
	q, e := C213Audit(p, v, m)
	if e != nil {
		t.Fatal(e)
	}
	late := v[0]
	late.AvailableAt = 12
	late.Price = -1
	late.Identity.Source = "bad"
	r, e := C213Audit(p, append(v, late), m)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(r, e)
	}
	r, e = C213Audit(p, v[1:], m)
	if e != nil || r.FillKnown || r.MarkKnown {
		t.Fatal(r, e)
	}
	p.Cutoff = 21
	r, e = C213Audit(p, v, m)
	want, e2 := C213Audit(p, v[:2], C213Mark{})
	if e != nil || e2 != nil || !reflect.DeepEqual(r, want) || r.FillKnown {
		t.Fatal(r, e, e2)
	}
}
func TestC213RealDuplicateAndBounds(t *testing.T) {
	p, v, m := c213fixture()
	for _, mut := range []func(*C213Plan, []C213Trade){func(p *C213Plan, v []C213Trade) { v[0].Price = -1 }, func(p *C213Plan, v []C213Trade) { v[0].AvailableAt = 9 }, func(p *C213Plan, v []C213Trade) { v[1] = v[0] }, func(p *C213Plan, v []C213Trade) { p.Quantity = 1000001 }, func(p *C213Plan, v []C213Trade) { v[0].Identity.Instrument = "B" }} {
		p, v, m = c213fixture()
		mut(&p, v)
		if q, e := C213Audit(p, v, m); e == nil {
			t.Fatal(q)
		}
	}
}

func TestC213ForeignLateIsNotTransportEvidence(t *testing.T) {
	p, v, m := c213fixture()
	absence, e := C213Audit(p, v[1:], m)
	if e != nil {
		t.Fatal(e)
	}
	late := v[0]
	late.AvailableAt = 12
	late.Identity.Source = "foreign"
	late.Price = -1
	q, e := C213Audit(p, append(append([]C213Trade(nil), v[1:]...), late), m)
	if e != nil || !reflect.DeepEqual(q, absence) {
		t.Fatal(q, e)
	}
	late.Identity = v[0].Identity
	q, e = C213Audit(p, append(append([]C213Trade(nil), v[1:]...), late), m)
	if e != nil || q.Late != 1 {
		t.Fatal(q, e)
	}
}
