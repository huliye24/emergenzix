package strategy

import (
	"reflect"
	"testing"
)

func c111Fixture() (C111Plan, []C111Bar) {
	p := C111Plan{"SYNTHETIC_ONLY", "SYNTHETIC_PRICE_ATOM", "fixture", 1, 2, 2, 1, 11, 4, 2, 5, 2}
	r := []C111Bar{{C111PlanSHA(p), 2, 2, true, 100, 101, 99, 100}, {C111PlanSHA(p), 4, 4, true, 101, 102, 100, 101}, {C111PlanSHA(p), 6, 6, true, 100, 102, 99, 100}, {C111PlanSHA(p), 8, 8, true, 104, 106, 104, 105}, {C111PlanSHA(p), 10, 10, true, 95, 96, 94, 95}}
	return p, r
}
func TestC111States(t *testing.T) {
	p, b := c111Fixture()
	cp := append([]C111Bar(nil), b...)
	q, e := C111Classify(p, b)
	want := []string{"UNKNOWN", "UNKNOWN", "BALANCE", "UPWARD_IMPULSE", "DOWNWARD_IMPULSE"}
	if e != nil || q.Known != 5 || q.ActualVerified || q.TradingPermitted || !reflect.DeepEqual(cp, b) {
		t.Fatal(q, e)
	}
	for i, v := range want {
		if q.Points[i].State != v {
			t.Fatal(i, q.Points[i])
		}
	}
}
func TestC111PIT(t *testing.T) {
	p, b := c111Fixture()
	p.Cutoff = 7
	a, e := C111Classify(p, b)
	if e != nil || a.NotDue != 2 || len(a.Points) != 3 {
		t.Fatal(a, e)
	}
	p.Cutoff = 11
	z, e := C111Classify(p, b)
	if e != nil || !reflect.DeepEqual(a.Points, z.Points[:3]) {
		t.Fatal(a, z, e)
	}
	b[1].AvailableAt = 7
	z, e = C111Classify(p, b)
	if e != nil || z.Late != 1 || z.Points[2].State != "UNKNOWN" || z.Points[3].State != "UNKNOWN" {
		t.Fatal(z, e)
	}
}
func TestC111Invalid(t *testing.T) {
	p, b := c111Fixture()
	b[0].High = 98
	if _, e := C111Classify(p, b); e == nil {
		t.Fatal("bad OHLC")
	}
	p, b = c111Fixture()
	if _, e := C111Classify(p, append(b, b[0])); e == nil {
		t.Fatal("duplicate")
	}
}

func TestC111LateIsolation(t *testing.T) {
	p, r := c111Fixture()
	base, e := C111Classify(p, r)
	if e != nil {
		t.Fatal(e)
	}
	late := r[0]
	late.AvailableAt = late.CloseAt + p.DecisionLag + 1
	late.High = -99
	q, e := C111Classify(p, append(r, late))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Fatal("late duplicate changed timely report", q, e)
	}
	late.CloseAt = p.StartClose + 1
	late.AvailableAt = late.CloseAt + p.DecisionLag + 1
	q, e = C111Classify(p, append(r, late))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Fatal("late off-grid changed timely report", q, e)
	}
	late = r[0]
	late.AvailableAt = late.CloseAt + p.DecisionLag + 1
	late.High = -99
	q, e = C111Classify(p, append(r[1:], late, late))
	if e != nil || q.Late != 1 {
		t.Fatal("late-only schedule count", q, e)
	}
	late.AvailableAt = late.CloseAt
	if _, e = C111Classify(p, append(r[1:], late)); e == nil {
		t.Fatal("visible timely malformed accepted")
	}
}
func TestC111PlanBinding(t *testing.T) {
	p, r := c111Fixture()
	q, e := C111Classify(p, r)
	if e != nil || q.PlanSHA != C111PlanSHA(p) || q.Cutoff != p.Cutoff {
		t.Fatal(q, e)
	}
	p.RangeWidth++
	if _, e := C111Classify(p, r); e == nil {
		t.Fatal("relabel threshold")
	}
	p, r = c111Fixture()
	p.FixtureID += "other"
	if _, e := C111Classify(p, r); e == nil {
		t.Fatal("relabel fixture")
	}
	p, r = c111Fixture()
	p.Cutoff = 3
	q, e = C111Classify(p, r)
	if e != nil || q.PlanSHA != r[0].PlanSHA || q.Cutoff != 3 {
		t.Fatal(q, e)
	}
	r[0].PlanSHA = ""
	if _, e := C111Classify(p, r); e == nil {
		t.Fatal("unbound")
	}
}
func TestC111FutureNoReceipt(t *testing.T) {
	p, r := c111Fixture()
	p.Cutoff = 3
	base, e := C111Classify(p, r[:1])
	if e != nil {
		t.Fatal(e)
	}
	phantom := C111Bar{CloseAt: 5, PlanSHA: "future-unbound"}
	q, e := C111Classify(p, append(r[:1], phantom))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Fatal("future no receipt changed prefix", q, e)
	}
	phantom.CloseAt = 2
	if _, e := C111Classify(p, append(r[:1], phantom)); e == nil {
		t.Fatal("due unbound placeholder accepted")
	}
	phantom.CloseAt = 5
	phantom.Known = true
	if _, e := C111Classify(p, append(r[:1], phantom)); e == nil {
		t.Fatal("known receipt without availability accepted")
	}
}
