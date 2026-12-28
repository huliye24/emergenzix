package strategy

import (
	"math"
	"reflect"
	"testing"
)

func KILPRN05Fixture() (KILPRN05Plan, []KILPRN05Receipt) {
	p := KILPRN05Plan{Candidates: []string{"A", "B", "C"}, Rules: []KILPRN05Rule{{ID: "cheap", IndependentPure: true}, {ID: "expensive", IndependentPure: true}}, Orders: [][]string{{"cheap", "expensive"}, {"expensive", "cheap"}}, MaxWork: 1000}
	r := []KILPRN05Receipt{{"A", "cheap", "REJECT", true, 1}, {"A", "expensive", "REJECT", true, 100}, {"B", "cheap", "PASS", true, 1}, {"B", "expensive", "REJECT", true, 100}, {"C", "cheap", "PASS", true, 1}, {"C", "expensive", "PASS", true, 100}}
	return p, r
}
func TestKILPRN05Overlap(t *testing.T) {
	p, r := KILPRN05Fixture()
	got, e := KILPRN05Audit(p, r, true, 501)
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(got.Overlap, [][]int{{1, 1}, {1, 2}}) || !reflect.DeepEqual(got.Unique, []int{0, 1}) || got.Orders[0].Work != 203 || got.Orders[1].Work != 301 || !got.InvariantEstablished || !reflect.DeepEqual(got.Orders[0].Admitted, []string{"C"}) || !reflect.DeepEqual(got.Orders[1].Admitted, []string{"C"}) || got.ActualWork != 501 || !got.CostIsModeled {
		t.Fatal(got)
	}
}
func TestKILPRN05UnknownGuard(t *testing.T) {
	p, r := KILPRN05Fixture()
	r[4].Verdict = "UNKNOWN"
	r[4].WorkKnown = false
	r[4].Work = 0
	r[5].Verdict = "GUARD"
	got, e := KILPRN05Audit(p, r, false, 0)
	if e != nil || got.InvariantEstablished || got.ActualKnown || got.Orders[0].WorkKnown || got.Orders[0].IncrementalUnknown[0] != 1 || got.Orders[1].IncrementalGuard[1] != 1 || len(got.Orders[0].Admitted) != 0 {
		t.Fatal(got, e)
	}
}
func TestKILPRN05Invalid(t *testing.T) {
	for _, f := range []func(*KILPRN05Plan, []KILPRN05Receipt){func(p *KILPRN05Plan, r []KILPRN05Receipt) { p.Rules[1].Requires = []string{"cheap"} }, func(p *KILPRN05Plan, r []KILPRN05Receipt) { r[1] = r[0] }, func(p *KILPRN05Plan, r []KILPRN05Receipt) { p.MaxWork = math.MaxUint64; r[0].Work = math.MaxUint64 }, func(p *KILPRN05Plan, r []KILPRN05Receipt) { p.Candidates[1] = "A" }} {
		p, r := KILPRN05Fixture()
		f(&p, r)
		g, e := KILPRN05Audit(p, r, false, 0)
		if e == nil || !reflect.DeepEqual(g, KILPRN05Result{}) {
			t.Fatal(g, e)
		}
	}
}

func TestKILPRN05ReviewerUnique(t *testing.T) {
	p, r := KILPRN05Fixture()
	r[1].Verdict = "UNKNOWN"
	r[2].Verdict = "GUARD"
	g, e := KILPRN05Audit(p, r, false, 0)
	if e != nil || !reflect.DeepEqual(g.Unique, []int{0, 0}) {
		t.Errorf("unresolved verdict promoted to confirmed unique: %+v %v", g, e)
	}
}

func TestKILPRN05ReviewerCensus(t *testing.T) {
	p, r := KILPRN05Fixture()
	r[1].Verdict = "UNKNOWN"
	r[2].Verdict = "GUARD"
	g, e := KILPRN05Audit(p, r, false, 0)
	if e != nil || !g.OverlapLowerBound || !reflect.DeepEqual(g.AmbiguousUnique, []int{1, 1}) || !reflect.DeepEqual(g.Guard, []int{1, 0}) || !reflect.DeepEqual(g.Unknown, []int{0, 1}) || len(g.Census) != 6 {
		t.Fatal(g, e)
	}
	r[1].Verdict = "PASS"
	if g.Census[1].Verdict != "UNKNOWN" {
		t.Fatal("alias")
	}
}
