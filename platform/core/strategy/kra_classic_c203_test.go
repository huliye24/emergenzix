package strategy

import (
	"reflect"
	"testing"
)

func c203Fixture() (C203Plan, []C203Quote) {
	p := C203Plan{"SYNTHETIC_HOLDOUT", "data", "v1", "BTC", "venue", "source", "allin", "PRICE_TICKS_QUANTITY_ATOMS", "LONG", 1, 10, 30, 10, 100, 5, 1, 3, 1}
	h := C203PlanSHA(p)
	return p, []C203Quote{{h, 10, 10, 110, 111, 5, 5, true}, {h, 20, 20, 90, 91, 2, 2, true}, {h, 30, 30, 80, 81, 1, 1, true}}
}
func TestC203DelayPartialFailure(t *testing.T) {
	p, q := c203Fixture()
	r, e := C203Evaluate(p, q)
	if e != nil || !r.Baseline.NetKnown || r.Baseline.NetAtoms != 45 || !r.Delayed.FailureKnown || !r.Delayed.ExitFailed || r.Delayed.Filled != 3 || r.Delayed.PartialEvents != 2 || r.Delayed.NetKnown || r.ActualVerified {
		t.Fatal(r, e)
	}
	p, q = c203Fixture()
	p.Side = "SHORT"
	h := C203PlanSHA(p)
	for i := range q {
		q[i].PlanSHA = h
	}
	r, e = C203Evaluate(p, q)
	if e != nil || r.Baseline.NetAtoms != -60 {
		t.Fatal(r, e)
	}
}
func TestC203MissingLateAndPrefix(t *testing.T) {
	p, q := c203Fixture()
	p.Cutoff = 20
	q[2].AvailableAt = 31
	q[2].BidTicks = -1
	a, e := C203Evaluate(p, q)
	b, e2 := C203Evaluate(p, q[:2])
	if e != nil || e2 != nil || !reflect.DeepEqual(a, b) || a.Delayed.Status != "PENDING" {
		t.Fatal(a, b, e, e2)
	}
	p, q = c203Fixture()
	q[1].AvailableAt = 21
	q[1].BidTicks = -1
	a, e = C203Evaluate(p, q)
	if e != nil || a.Delayed.FailureKnown || a.Delayed.Status != "UNKNOWN_INCOMPLETE_PATH" || a.Delayed.Late != 1 {
		t.Fatal(a, e)
	}
}
func TestC203IdentityAndReference(t *testing.T) {
	p, q := c203Fixture()
	before := append([]C203Quote(nil), q...)
	for a := int64(1); a <= 5; a++ {
		q[1].BidQty = a
		q[2].BidQty = 5
		res, e := C203Evaluate(p, q)
		if e != nil || !res.Delayed.NetKnown || res.Delayed.NetAtoms != a*(-11)+(5-a)*(-21) {
			t.Fatal(a, res, e)
		}
	}
	q = before
	orig := append([]C203Quote(nil), q...)
	a, e := C203Evaluate(p, q)
	if e != nil || !reflect.DeepEqual(q, orig) {
		t.Fatal(e)
	}
	q[0], q[2] = q[2], q[0]
	b, e := C203Evaluate(p, q)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal(a, b, e)
	}
	if _, e := C203Evaluate(p, append(q, q[0])); e == nil {
		t.Fatal("duplicate")
	}
}

func TestC203LateForeignCannotPoisonHistory(t *testing.T) {
	p, q := c203Fixture()
	want, e := C203Evaluate(p, q)
	if e != nil {
		t.Fatal(e)
	}
	f := q[1]
	f.AvailableAt = 21
	f.PlanSHA = "foreign"
	f.BidTicks = -1
	for _, rows := range [][]C203Quote{append([]C203Quote{f}, q...), append(append([]C203Quote(nil), q...), f)} {
		got, e := C203Evaluate(p, rows)
		if e != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("late foreign poisons timely history: %v", e)
		}
	}
	f.AvailableAt = f.EventAt
	if _, e := C203Evaluate(p, append(append([]C203Quote(nil), q...), f)); e == nil {
		t.Error("timely foreign accepted")
	}
}
