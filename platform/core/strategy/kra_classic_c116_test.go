package strategy

import (
	"reflect"
	"testing"
)

func c116Fixture() (C116Plan, []C116Mark) {
	p := C116Plan{"SYNTHETIC_ONLY", "SYNTHETIC_PRICE_ATOM", "fixture", 1, 2, 2, 1, 13, 90, 110, 2, 1, 0, 1, 3}
	r := []C116Mark{{C116PlanSHA(p), 2, 2, true, 90}, {C116PlanSHA(p), 4, 4, true, 100}, {C116PlanSHA(p), 6, 6, true, 110}, {C116PlanSHA(p), 8, 8, true, 115}, {C116PlanSHA(p), 10, 10, true, 90}, {C116PlanSHA(p), 12, 12, true, 110}}
	return p, r
}
func TestC116Range(t *testing.T) {
	p, m := c116Fixture()
	cp := append([]C116Mark(nil), m...)
	q, e := C116Evaluate(p, m)
	if e != nil || !q.Stopped || !q.Complete || q.Evaluated != 2 || q.EdgeCases != 2 || q.KnownNet != 1 || q.KnownBaseline != 0 || q.LossCases != 1 || q.WorstNet != -7 || q.CheckpointDrawdown != 7 || q.Pairs[2].Status != "AFTER_RANGE_INVALIDATION" || q.ActualVerified || q.TradingPermitted || !reflect.DeepEqual(cp, m) {
		t.Fatal(q, e)
	}
}
func TestC116FlatAndMissing(t *testing.T) {
	p, m := c116Fixture()
	m[0].Price = 100
	m[3].Price = 100
	q, e := C116Evaluate(p, m)
	if e != nil || q.FlatCases != 1 || !q.Complete || q.KnownNet != 26 {
		t.Fatal(q, e)
	}
	m[0].AvailableAt = 5
	q, e = C116Evaluate(p, m)
	if e != nil || q.Late != 1 || q.Complete || q.Evaluated != 0 {
		t.Fatal(q, e)
	}
}
func TestC116Invalid(t *testing.T) {
	p, m := c116Fixture()
	if _, e := C116Evaluate(p, append(m, m[0])); e == nil {
		t.Fatal("duplicate")
	}
	p, m = c116Fixture()
	p.EdgeWidth = 10
	if _, e := C116Evaluate(p, m); e == nil {
		t.Fatal("overlapping edge")
	}
}

func TestC116LateIsolation(t *testing.T) {
	p, r := c116Fixture()
	base, e := C116Evaluate(p, r)
	if e != nil {
		t.Fatal(e)
	}
	late := r[0]
	late.AvailableAt = late.EventAt + p.DecisionLag + 1
	late.Price = -99
	q, e := C116Evaluate(p, append(r, late))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Fatal("late duplicate changed timely report", q, e)
	}
	late.EventAt = p.StartAt + 1
	late.AvailableAt = late.EventAt + p.DecisionLag + 1
	q, e = C116Evaluate(p, append(r, late))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Fatal("late off-grid changed timely report", q, e)
	}
	late = r[0]
	late.AvailableAt = late.EventAt + p.DecisionLag + 1
	late.Price = -99
	q, e = C116Evaluate(p, append(r[1:], late, late))
	if e != nil || q.Late != 1 {
		t.Fatal("late-only schedule count", q, e)
	}
	late.AvailableAt = late.EventAt
	if _, e = C116Evaluate(p, append(r[1:], late)); e == nil {
		t.Fatal("visible timely malformed accepted")
	}
}
func TestC116PlanBinding(t *testing.T) {
	p, r := c116Fixture()
	q, e := C116Evaluate(p, r)
	if e != nil || q.PlanSHA != C116PlanSHA(p) || q.Cutoff != p.Cutoff {
		t.Fatal(q, e)
	}
	p.Lower++
	if _, e := C116Evaluate(p, r); e == nil {
		t.Fatal("relabel threshold")
	}
	p, r = c116Fixture()
	p.FixtureID += "other"
	if _, e := C116Evaluate(p, r); e == nil {
		t.Fatal("relabel fixture")
	}
	p, r = c116Fixture()
	p.Cutoff = 3
	q, e = C116Evaluate(p, r)
	if e != nil || q.PlanSHA != r[0].PlanSHA || q.Cutoff != 3 {
		t.Fatal(q, e)
	}
	r[0].PlanSHA = ""
	if _, e := C116Evaluate(p, r); e == nil {
		t.Fatal("unbound")
	}
}
func TestC116FutureNoReceipt(t *testing.T) {
	p, r := c116Fixture()
	p.Cutoff = 3
	base, e := C116Evaluate(p, r[:1])
	if e != nil {
		t.Fatal(e)
	}
	phantom := C116Mark{EventAt: 5, PlanSHA: "future-unbound"}
	q, e := C116Evaluate(p, append(r[:1], phantom))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Fatal("future no receipt changed prefix", q, e)
	}
	phantom.EventAt = 2
	if _, e := C116Evaluate(p, append(r[:1], phantom)); e == nil {
		t.Fatal("due unbound placeholder accepted")
	}
	phantom.EventAt = 5
	phantom.Known = true
	if _, e := C116Evaluate(p, append(r[:1], phantom)); e == nil {
		t.Fatal("known receipt without availability accepted")
	}
}
