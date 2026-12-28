package strategy

import (
	"reflect"
	"testing"
)

func c107Fixture() (C107Plan, []C107Row) {
	return C107Plan{"SYNTHETIC_ONLY", "SYNTHETIC_CASH_ATOM", "fixture", 1, 2, 1, 4, 100, 3}, []C107Row{{EventAt: 2, AvailableAt: 2, Known: true, GrossRealized: 55, Fee: 4, FundingDebit: -1, Slip: 2, WithdrawalMarker: 20}, {EventAt: 3, AvailableAt: 3, Known: true, GrossRealized: -120}, {EventAt: 4, AvailableAt: 4, Known: true, GrossRealized: 1000}}
}
func TestC107Comparison(t *testing.T) {
	p, r := c107Fixture()
	cp := append([]C107Row(nil), r...)
	q, e := C107Compare(p, r)
	if e != nil || q.Complete || q.PairedPrefix != 2 || q.RetainedMargin != 30 || q.IsolatedMargin != -20 || q.ProtectedPool != 50 || q.IsolatedTotal != 30 || q.RetainedTotal != 30 || q.NetSettled != -70 || !q.IsolatedExhausted || q.RetainedExhausted || q.WithdrawalMarkers != 1 || q.TotalDrawdown != 120 || q.ActualVerified || q.TradingPermitted || !reflect.DeepEqual(cp, r) {
		t.Fatal(q, e)
	}
}
func TestC107Missing(t *testing.T) {
	p, r := c107Fixture()
	a, e := C107Compare(p, r[:1])
	if e != nil || a.Complete || a.PairedPrefix != 1 || a.Missing != 2 {
		t.Fatal(a, e)
	}
	r[1].AvailableAt = 5
	r[1].Fee = -1
	b, e := C107Compare(p, r[:2])
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal(a, b, e)
	}
	p.Cutoff = 2
	b, e = C107Compare(p, r[:1])
	if e != nil || b.NotDue != 2 || b.Missing != 0 {
		t.Fatal(b, e)
	}
}
func TestC107CompleteAndInvalid(t *testing.T) {
	p, r := c107Fixture()
	r[1].GrossRealized = -10
	q, e := C107Compare(p, r)
	if e != nil || !q.Complete || q.IsolatedTotal != 1140 || q.RetainedTotal != 1140 || q.ProtectedPool != 1050 || q.IsolatedMargin != 90 {
		t.Fatal(q, e)
	}
	r[0].WithdrawalMarker = -1
	if _, e := C107Compare(p, r); e == nil {
		t.Fatal("negative marker")
	}
	p, r = c107Fixture()
	if _, e := C107Compare(p, append(r, r[0])); e == nil {
		t.Fatal("duplicate")
	}
}
