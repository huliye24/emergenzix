package strategy

import (
	"reflect"
	"testing"
)

func c173Fixture() (C173Plan, []C173Snapshot) {
	id := C173ID{"SYNTHETIC_ENGINEERING", "D", "V", "S", "M", "PRICE_TICKS", "BASE_LOTS", "UTC_UNIX_MS"}
	p := C173Plan{id, 999, 2000, 1000, 4000, 10, 3, 2}
	r := []C173Snapshot{}
	for i := 0; i < p.Count; i++ {
		e := p.FirstEnd + int64(i)*p.Step
		r = append(r, C173Snapshot{id, e, e, p.FirstSequence + uint64(i), true, true, []C173Level{{101, 10}, {102, 5}}, []C173Level{{99, 8}, {98, 3}}})
	}
	return p, r
}
func TestC173ExactMassAndDirection(t *testing.T) {
	p, v := c173Fixture()
	before := append([]C173Snapshot(nil), v...)
	r, e := C173Replay(p, v)
	if e != nil || r.Known != 3 || r.Rows[0].Numerator != 4 || r.Rows[0].Denominator != 26 || r.TradingPermitted || r.ActualReplayStatus != "HOLD_NO_REAL_EVENT_REPLAY" || !reflect.DeepEqual(before, v) {
		t.Fatal(r, e)
	}
	v[1].Asks = nil
	v[2].Bids = nil
	r, e = C173Replay(p, v)
	if e != nil || r.Rows[1].Numerator != -11 || r.Rows[1].Denominator != 11 || r.Rows[2].Numerator != 15 || r.Rows[2].Denominator != 15 {
		t.Fatal(r, e)
	}
}
func TestC173MissingEmptyAndLate(t *testing.T) {
	p, v := c173Fixture()
	v[0].Asks = nil
	v[0].Bids = nil
	v[1].Complete = false
	r, e := C173Replay(p, v)
	if e != nil || r.Known != 1 || r.Unknown != 2 || r.Rows[0].Known || r.Rows[1].Known {
		t.Fatal(r, e)
	}
	p, v = c173Fixture()
	q, e := C173Replay(p, append(v[:1:1], v[2:]...))
	if e != nil {
		t.Fatal(e)
	}
	late := v[1]
	late.AvailableAt++
	late.Identity.Source = "wrong"
	late.Asks = []C173Level{{-1, -1}}
	r, e = C173Replay(p, []C173Snapshot{v[0], late, v[2]})
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, r, e)
	}
	p.Cutoff = 3000
	r, e = C173Replay(p, v)
	if e != nil || r.Due != 2 || r.NotDue != 1 || r.Known != 2 {
		t.Fatal(r, e)
	}
}
func TestC173RejectInvalid(t *testing.T) {
	for _, mut := range []func(*C173Snapshot){func(x *C173Snapshot) { x.Asks[0].QuantityLot = -1 }, func(x *C173Snapshot) { x.Asks[0].PriceTick = 98 }, func(x *C173Snapshot) { x.Bids[1].PriceTick = 99 }, func(x *C173Snapshot) { x.Sequence++ }, func(x *C173Snapshot) { x.Identity.Version = "other" }, func(x *C173Snapshot) { x.AvailableAt-- }} {
		p, v := c173Fixture()
		mut(&v[0])
		if _, e := C173Replay(p, v); e == nil {
			t.Fatal("invalid accepted")
		}
	}
	p, v := c173Fixture()
	if _, e := C173Replay(p, append(v, v[0])); e == nil {
		t.Fatal("duplicate")
	}
}
