package strategy

import (
	"reflect"
	"testing"
)

func c170Fixture() (C170Plan, []C170Observation) {
	id := C170Identity{"SYNTHETIC_ENGINEERING", "D", "V", "S", "M", "BASIS_POINTS", "BASE_LOTS", "UTC_UNIX_MS"}
	p := C170Plan{id, 9, 20, 10, 41, 3, 3, 4, 6, 2, 10}
	r := []C170Observation{}
	for i, v := range []int64{3, -4, 5} {
		e := p.FirstEnd + int64(i)*p.Step
		r = append(r, C170Observation{id, e, e, true, v, 2, 10})
	}
	return p, r
}
func TestC170ExactRMSAndGate(t *testing.T) {
	p, v := c170Fixture()
	before := append([]C170Observation(nil), v...)
	r, e := C170Audit(p, v)
	if e != nil || !r.Eligible || !r.MetricsKnown || r.SumSquaredReturnBP != 50 || r.TotalTrades != 6 || r.TotalLots != 30 || r.TradingPermitted || !reflect.DeepEqual(before, v) {
		t.Fatal(r, e)
	}
	p.MinRMSBP = 5
	r, e = C170Audit(p, v)
	if e != nil || r.Eligible || !r.MetricsKnown {
		t.Fatal(r, e)
	}
	p, v = c170Fixture()
	for i := range v {
		v[i].Trades = 0
		v[i].Lots = 0
	}
	r, e = C170Audit(p, v)
	if e != nil || r.Eligible {
		t.Fatal(r, e)
	}
	p, v = c170Fixture()
	p.MinObservations = 4
	r, e = C170Audit(p, v)
	if e != nil || r.Eligible || r.Status != "INSUFFICIENT_OBSERVATIONS" {
		t.Fatal(r, e)
	}
}
func TestC170MissingFutureAndCutoff(t *testing.T) {
	p, v := c170Fixture()
	late := v[1]
	late.AvailableAt = p.Cutoff + 1
	late.Identity.Source = "bad"
	late.End = -1
	a, e := C170Audit(p, []C170Observation{v[0], v[2]})
	b, e2 := C170Audit(p, []C170Observation{late, v[2], v[0]})
	if e != nil || e2 != nil || !reflect.DeepEqual(a, b) || a.Eligible || a.Missing != 1 || a.MetricsKnown {
		t.Fatal(a, b, e, e2)
	}
	p.Cutoff = 30
	a, e = C170Audit(p, v)
	if e != nil || a.NotDue != 1 || a.Missing != 0 || a.Eligible {
		t.Fatal(a, e)
	}
}
func TestC170Invalid(t *testing.T) {
	for _, mut := range []func(*C170Observation){func(x *C170Observation) { x.Lots = 0 }, func(x *C170Observation) { x.Trades = -1 }, func(x *C170Observation) { x.AvailableAt-- }, func(x *C170Observation) { x.Identity.Version = "bad" }, func(x *C170Observation) { x.ReturnBP = 10001 }} {
		p, v := c170Fixture()
		mut(&v[0])
		if _, e := C170Audit(p, v); e == nil {
			t.Fatal("invalid accepted")
		}
	}
	p, v := c170Fixture()
	if _, e := C170Audit(p, append(v, v[0])); e == nil {
		t.Fatal("duplicate")
	}
}

func TestC170ReportBindsFrozenProtocol(t *testing.T) {
	p, v := c170Fixture()
	a, e := C170Audit(p, v)
	p.MinMeanLots = 9
	b, e2 := C170Audit(p, v)
	if e != nil || e2 != nil || !a.Eligible || !b.Eligible || reflect.DeepEqual(a, b) {
		t.Fatal("different plans indistinguishable", e, e2)
	}
}

func TestC170PlanValueCopy(t *testing.T) {
	p, v := c170Fixture()
	original := p
	r, e := C170Audit(p, v)
	p.MinMeanLots = 1
	p.Cutoff = 99
	p.Identity.Source = "changed"
	if e != nil || r.Plan != original {
		t.Fatal(r, e)
	}
}
