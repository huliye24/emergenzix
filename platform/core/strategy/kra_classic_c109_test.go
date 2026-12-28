package strategy

import (
	"reflect"
	"testing"
)

func c109Fixture() (C109Plan, []C109Row) {
	p := C109Plan{"SYNTHETIC_ONLY", "SYNTHETIC_CASH_ATOM", "fixture", 1, 2, 1, 4, 100, 3}
	r := []C109Row{{EventAt: 2, AvailableAt: 2, Known: true, ExternalFlow: 50, UnrealizedMark: 100}, {EventAt: 3, AvailableAt: 3, Known: true, GrossRealized: 20, Fee: 5, FundingDebit: -2, Slip: 1, UnrealizedMark: 0}, {EventAt: 4, AvailableAt: 4, Known: true, ExternalFlow: -30, GrossRealized: -40, UnrealizedMark: 5}}
	for i := range r {
		r[i].PlanSHA = C109PlanSHA(p)
	}
	return p, r
}
func TestC109Separated(t *testing.T) {
	p, r := c109Fixture()
	copyR := append([]C109Row(nil), r...)
	q, e := C109Audit(p, r)
	if e != nil || !q.Complete || q.PeakEquity != 250 || q.TerminalEquity != 101 || q.RealizedNet != -24 || q.NetFlow != 20 || q.TerminalUnrealized != 5 || q.NetEconomicChange != -19 || q.PeakToLast != 149 || q.RawCheckpointDrawdown != 149 || q.FlowAdjustedCheckpointDrawdown != 119 || q.ActualVerified || q.TradingPermitted || !reflect.DeepEqual(r, copyR) {
		t.Fatal(q, e)
	}
}
func TestC109Missing(t *testing.T) {
	p, r := c109Fixture()
	a, e := C109Audit(p, r[:1])
	if e != nil || a.Complete || a.Prefix != 1 || a.Missing != 2 {
		t.Fatal(a, e)
	}
	r[1].AvailableAt = 5
	r[1].Fee = -9
	b, e := C109Audit(p, r[:2])
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal(a, b, e)
	}
	p.Cutoff = 2
	b, e = C109Audit(p, r[:1])
	if e != nil || b.NotDue != 2 || b.Missing != 0 || b.Complete {
		t.Fatal(b, e)
	}
}
func TestC109Invalid(t *testing.T) {
	p, r := c109Fixture()
	r[0].Fee = -1
	if _, e := C109Audit(p, r); e == nil {
		t.Fatal("negative fee")
	}
	p, r = c109Fixture()
	if _, e := C109Audit(p, append(r, r[0])); e == nil {
		t.Fatal("duplicate")
	}
	r[0].Known = false
	if _, e := C109Audit(p, r); e == nil {
		t.Fatal("unknown payload")
	}
}
func TestC109PlanBinding(t *testing.T) {
	p, r := c109Fixture()
	q, e := C109Audit(p, r)
	if e != nil || q.PlanSHA != C109PlanSHA(p) || q.Cutoff != p.Cutoff {
		t.Fatal(q, e)
	}
	p.Initial++
	if _, e := C109Audit(p, r); e == nil {
		t.Fatal("relabel initial")
	}
	p, r = c109Fixture()
	p.FixtureID += "other"
	if _, e := C109Audit(p, r); e == nil {
		t.Fatal("relabel fixture")
	}
	p, r = c109Fixture()
	p.Cutoff = 2
	q, e = C109Audit(p, r)
	if e != nil || q.PlanSHA != r[0].PlanSHA || q.Cutoff != 2 || q.TotalsScope != "CONTIGUOUS_PREFIX_ONLY" {
		t.Fatal(q, e)
	}
	r[0].PlanSHA = ""
	if _, e := C109Audit(p, r); e == nil {
		t.Fatal("unbound")
	}
}
