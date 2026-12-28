package strategy

import (
	"reflect"
	"testing"
)

func c218fixture() (C218Plan, []C218Observation) {
	id := C218Identity{"SYNTHETIC_OFFLINE", "D", "V", "SYNTH", "price", "rsi", "frozen-rsi-v1", "INTEGER_PRICE_TICKS", "RSI_BP_0_10000", "UTC-ms"}
	p := C218Plan{id, 0, 10, 10, 1, 61, 6, 2, 500}
	v := []C218Observation{}
	for i, x := range [][2]int64{{100, 3000}, {90, 2000}, {85, 3000}, {100, 7000}, {105, 6000}, {104, 5000}} {
		end := int64(i+1) * 10
		v = append(v, C218Observation{id, end, end, end, x[0], x[1], true, true})
	}
	return p, v
}
func TestC218BullBearAndPriceBaseline(t *testing.T) {
	p, v := c218fixture()
	q, e := C218Audit(p, v)
	if e != nil || q.Expected != 4 || q.NewLow != 1 || q.NewHigh != 2 || q.Bullish != 1 || q.Bearish != 1 || q.NoDivergence != 2 || q.Rows[0].ReferenceEnd != 20 || q.Rows[0].ReferenceRSIBP != 2000 || q.Rows[2].ReferenceEnd != 40 || q.TradingPermitted {
		t.Fatal(q, e)
	}
}
func TestC218ClosedRolesAndFuture(t *testing.T) {
	p, v := c218fixture()
	before := append([]C218Observation(nil), v...)
	q, e := C218Audit(p, v)
	if e != nil || !reflect.DeepEqual(before, v) {
		t.Fatal(q, e)
	}
	late := v[2]
	late.PriceKnown = false
	late.PriceAvailableAt = 0
	late.Close = 0
	late.RSIAvailableAt = 32
	late.RSIBP = -1
	late.Identity.RSISource = "bad"
	// malformed late RSI-only duplicate must not change known current.
	r, e := C218Audit(p, append(v, late))
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(r, e)
	}
	p, v = c218fixture()
	v[2].RSIAvailableAt = 32
	v[2].RSIBP = -1
	r, e = C218Audit(p, v)
	if e != nil || r.Rows[0].PriceState != "NEW_LOW" || r.Rows[0].ComparisonKnown || r.Bullish != 0 || r.NewLow != 1 {
		t.Fatal(r, e)
	}
	p, v = c218fixture()
	v[1].PriceKnown = false
	v[1].PriceAvailableAt = 0
	v[1].Close = 0
	r, e = C218Audit(p, v)
	if e != nil || r.Rows[0].PriceKnown || r.Rows[1].PriceKnown {
		t.Fatal(r, e)
	}
}
func TestC218TieInvalidAndImmutable(t *testing.T) {
	p, v := c218fixture()
	v[0].Close = 90
	v[0].RSIBP = 4000
	q, e := C218Audit(p, v)
	if e != nil || q.Rows[0].ReferenceEnd != 20 || q.Bullish != 1 {
		t.Fatal(q, e)
	}
	for _, mut := range []func(*C218Plan, []C218Observation){func(p *C218Plan, v []C218Observation) { p.FrozenAt = 1 }, func(p *C218Plan, v []C218Observation) { v[0].RSIBP = 10001 }, func(p *C218Plan, v []C218Observation) { v[0].PriceAvailableAt = 9 }, func(p *C218Plan, v []C218Observation) { v[0].Identity.RSIRecipe = "other" }, func(p *C218Plan, v []C218Observation) {
		p.Identity.RSIUnit = "SECONDS"
		for i := range v {
			v[i].Identity = p.Identity
		}
	}, func(p *C218Plan, v []C218Observation) { v[1] = v[0] }} {
		p, v = c218fixture()
		mut(&p, v)
		if q, e = C218Audit(p, v); e == nil {
			t.Fatal(q)
		}
	}
}

func TestC218VisibleRoleIdentity(t *testing.T) {
	p, v := c218fixture()
	v[2].RSIAvailableAt = 32
	v[2].Identity.RSISource = "wrong"
	v[2].Identity.RSIRecipe = "wrong"
	v[2].Identity.RSIUnit = "wrong"
	q, e := C218Audit(p, v)
	if e != nil || q.Rows[0].PriceState != "NEW_LOW" || q.Rows[0].ComparisonKnown {
		t.Fatal(q, e)
	}
	p, v = c218fixture()
	v[2].PriceAvailableAt = 32
	v[2].Identity.PriceSource = "wrong"
	v[2].Identity.PriceUnit = "wrong"
	q, e = C218Audit(p, v)
	if e != nil || q.Rows[0].PriceKnown {
		t.Fatal(q, e)
	}
	p, v = c218fixture()
	v[2].Identity.RSISource = "wrong"
	if _, e = C218Audit(p, v); e == nil {
		t.Fatal("timely RSI identity accepted")
	}
	p, v = c218fixture()
	v[2].Identity.PriceSource = "wrong"
	if _, e = C218Audit(p, v); e == nil {
		t.Fatal("timely price identity accepted")
	}
}

func TestC218LateOnlyOffGridEnvelope(t *testing.T) {
	p, v := c218fixture()
	q, e := C218Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	late := v[2]
	late.End = 31
	late.PriceAvailableAt = 33
	late.RSIAvailableAt = 33
	late.Identity.PriceSource = "bad"
	late.Identity.RSISource = "bad"
	r, e := C218Audit(p, append(v, late))
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(r, e)
	}
	late.PriceAvailableAt = 32
	if _, e = C218Audit(p, append(v, late)); e == nil {
		t.Fatal("visible off-grid accepted")
	}
}
