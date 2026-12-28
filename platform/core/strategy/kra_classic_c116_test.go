package strategy

import (
	"reflect"
	"testing"
)

func c116Fixture() (C116Plan, []C116Mark) {
	return C116Plan{"SYNTHETIC_ONLY", "SYNTHETIC_PRICE_ATOM", "fixture", 1, 2, 2, 1, 13, 90, 110, 2, 1, 0, 1, 3}, []C116Mark{{2, 2, true, 90}, {4, 4, true, 100}, {6, 6, true, 110}, {8, 8, true, 115}, {10, 10, true, 90}, {12, 12, true, 110}}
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
