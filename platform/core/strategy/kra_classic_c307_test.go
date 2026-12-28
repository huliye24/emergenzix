package strategy

import (
	"reflect"
	"testing"
)

func c307fixture() (C307Plan, []C307Snapshot) {
	id := C307Identity{"SYNTHETIC_OFFLINE", "D", "V", "A", "book", "QUOTE_TICKS_PER_LOT", "LOTS", "QUOTE_TICKS", "UTC-ms"}
	p := C307Plan{id, 0, 25, []C307Trial{{"a", 10, 20, 21, 10, 100, 7}}}
	v := []C307Snapshot{{id, "a", "BASELINE", 10, 10, 99, 101, 20, 98, true, true}, {id, "a", "STRESS", 20, 20, 80, 120, 3, 75, true, true}}
	return p, v
}
func TestC307NoExitNotZeroRisk(t *testing.T) {
	p, v := c307fixture()
	q, e := C307Audit(p, v)
	if e != nil || q.Paired != 1 || q.NoStressExit != 1 || q.DepthContracted != 1 || q.SpreadWidened != 1 || q.Rows[0].BaselineLossUpper != 27 || q.Rows[0].StressLossUpper != 1007 || q.TradingPermitted {
		t.Fatal(q, e)
	}
	v[1].DepthLots = 10
	q, e = C307Audit(p, v)
	if e != nil || q.Rows[0].StressLossUpper != 257 {
		t.Fatal(q, e)
	}
	v[1].FloorKnown = false
	v[1].RecoveryFloorTick = 0
	q, e = C307Audit(p, v)
	if e != nil || q.Rows[0].StressLossUpper != 1007 {
		t.Fatal(q, e)
	}
}
func TestC307MissingAndPIT(t *testing.T) {
	p, v := c307fixture()
	q, e := C307Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	late := v[1]
	late.AvailableAt = 22
	late.Identity.Source = "bad"
	r, e := C307Audit(p, append(v, late))
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(r, e)
	}
	r, e = C307Audit(p, v[:1])
	if e != nil || r.Unknown != 1 || r.Rows[0].PairedKnown {
		t.Fatal(r, e)
	}
	p.Cutoff = 20
	r, e = C307Audit(p, v)
	if e != nil || r.NotDue != 1 || r.Paired != 0 {
		t.Fatal(r, e)
	}
}
func TestC307BoundAndInvalid(t *testing.T) {
	p, v := c307fixture()
	q, e := C307Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	q.Plan.Trials[0].ID = "changed"
	if p.Trials[0].ID != "a" {
		t.Fatal("alias")
	}
	for _, mut := range []func(*C307Plan, []C307Snapshot){func(p *C307Plan, v []C307Snapshot) { v[1].Ask = 79 }, func(p *C307Plan, v []C307Snapshot) { v[1].RecoveryFloorTick = 81 }, func(p *C307Plan, v []C307Snapshot) { v[1].AvailableAt = 19 }, func(p *C307Plan, v []C307Snapshot) { v[1] = v[0] }, func(p *C307Plan, v []C307Snapshot) { p.Trials[0].CostUpperTicks = -1 }, func(p *C307Plan, v []C307Snapshot) { v[1].Identity.Instrument = "B" }} {
		p, v = c307fixture()
		mut(&p, v)
		if q, e = C307Audit(p, v); e == nil {
			t.Fatal(q)
		}
	}
}

func TestC307UnknownPlaceholderIsNotReceipt(t *testing.T) {
	p, v := c307fixture()
	q, e := C307Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	blank := C307Snapshot{Identity: v[1].Identity, TrialID: v[1].TrialID, Role: v[1].Role, At: v[1].At}
	for _, rows := range [][]C307Snapshot{append([]C307Snapshot{blank}, v...), append(append([]C307Snapshot(nil), v...), blank)} {
		r, e := C307Audit(p, rows)
		if e != nil || !reflect.DeepEqual(q, r) {
			t.Fatal(r, e)
		}
	}
	r, e := C307Audit(p, append(v[:1:1], blank))
	want, e2 := C307Audit(p, v[:1])
	if e != nil || e2 != nil || !reflect.DeepEqual(r, want) {
		t.Fatal(r, e, e2)
	}
	blank.FloorKnown = true
	if _, e := C307Audit(p, append(v, blank)); e == nil {
		t.Fatal("malformed placeholder")
	}
	blank.FloorKnown = false
	blank.Identity.Source = "bad"
	if _, e := C307Audit(p, append(v, blank)); e == nil {
		t.Fatal("foreign placeholder")
	}
	if _, e := C307Audit(p, append(v, v[1])); e == nil {
		t.Fatal("duplicate actual receipt")
	}
}
