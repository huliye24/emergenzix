package strategy

import (
	"reflect"
	"testing"
)

func c193Fixture() (C193Plan, []C193Quote) {
	p := C193Plan{"SYNTHETIC_HOLDOUT", "data", "v1", "BTC", "venue", "source", "allin", "PRICE_TICKS_QUANTITY_ATOMS", 1, 50, 5, 10, 3, 2, []C193Case{{"a", 10, "LONG", 100, 2}, {"b", 30, "SHORT", 100, 3}}}
	h := C193PlanSHA(p)
	return p, []C193Quote{{h, "a", "REVIEW", 15, 15, 105, 106, 3, 3, true}, {h, "a", "BASELINE", 20, 20, 90, 91, 3, 3, true}, {h, "b", "REVIEW", 35, 35, 97, 98, 5, 5, true}, {h, "b", "BASELINE", 40, 40, 80, 81, 5, 5, true}}
}
func TestC193KnownBoundary(t *testing.T) {
	p, q := c193Fixture()
	r, e := C193Evaluate(p, q)
	if e != nil || r.Confirmed != 1 || r.NotConfirmed != 1 || r.PairedKnown != 2 || r.Rows[0].ReviewNet != 6 || r.Rows[1].ReviewNet != 0 || r.Rows[0].BaselineNet != -24 || r.Rows[1].BaselineNet != 51 || r.ActualVerified {
		t.Fatal(r, e)
	}
	for x := int64(95); x < 110; x++ {
		q[0].BidTicks = x
		q[0].AskTicks = x + 1
		r, e = C193Evaluate(p, q)
		if e != nil || r.Rows[0].ReviewNet != (x-102)*2 || (r.Rows[0].Hypothesis == "CONFIRMED_AT_DEADLINE") != (x >= 105) {
			t.Fatal(x, r, e)
		}
	}
}
func TestC193FutureIsolationAndNoLiquidity(t *testing.T) {
	p, q := c193Fixture()
	p.Cutoff = 15
	q[1].AskTicks = -1
	a, e := C193Evaluate(p, q)
	b, e2 := C193Evaluate(p, q[:1])
	if e != nil || e2 != nil || !reflect.DeepEqual(a, b) || a.Pending != 1 || a.PairedKnown != 0 {
		t.Fatal(a, b, e, e2)
	}
	p, q = c193Fixture()
	q[0].BidQty = 1
	q[2].AvailableAt = 36
	q[2].AskTicks = -1
	a, e = C193Evaluate(p, q)
	if e != nil || a.Unknown != 2 || a.NoLiquidity != 1 || a.Rows[1].ReviewStatus != "UNKNOWN_LATE" || a.ReviewKnown != 0 {
		t.Fatal(a, e)
	}
}
func TestC193IdentityAndImmutable(t *testing.T) {
	p, q := c193Fixture()
	old := append([]C193Quote(nil), q...)
	a, e := C193Evaluate(p, q)
	if e != nil || !reflect.DeepEqual(old, q) {
		t.Fatal(e)
	}
	q[0], q[3] = q[3], q[0]
	b, e := C193Evaluate(p, q)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal(a, b, e)
	}
	if _, e := C193Evaluate(p, append(q, q[0])); e == nil {
		t.Fatal("duplicate")
	}
	p.CostPerUnit++
	if _, e := C193Evaluate(p, q); e == nil {
		t.Fatal("unbound cost")
	}
}
