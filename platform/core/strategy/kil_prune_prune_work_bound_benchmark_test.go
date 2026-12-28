package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestKILPRN07Bound(t *testing.T) {
	for _, v := range []KILPRN07Plan{{3, math.MaxUint64, 2, 1, math.MaxUint64}, {1, 2, 2, 2, 0}, {3, 2, 1, 1, 14}} {
		if !KILPRN07Bound(v).Overbudget {
			t.Fatal(v)
		}
	}
	if g := KILPRN07Bound(KILPRN07Plan{3, 2, 1, 1, 15}); g.Overbudget || g.Bound != 15 {
		t.Fatal(g)
	}
}
func KILPRN07Fixture() (KILPRN07Plan, []KILPRN07Pair) {
	p := KILPRN07Plan{3, 2, 1, 1, 15}
	s := KILPRN07Setting{"w", "Go1.22.2", "cpu", "cold", "fixed"}
	a := KILPRN07Receipt{"1", s, KILPRN07Work{15, 14, 10, 8}, true, 10, 8, 2, []string{"a", "b"}, true}
	b := KILPRN07Receipt{"1", s, KILPRN07Work{12, 9, 5, 4}, true, 20, 4, 1, []string{"b", "a"}, true}
	c, d := a, b
	c.PairID = "2"
	d.PairID = "2"
	c.NsPerOp = 11
	d.NsPerOp = 21
	return p, []KILPRN07Pair{{a, b}, {c, d}}
}
func TestKILPRN07NegativePerformance(t *testing.T) {
	p, r := KILPRN07Fixture()
	g, e := KILPRN07Audit(p, r)
	if e != nil || g.Status != "COMPARABLE_RECEIPTS" || !g.Slower || !g.FewerEvaluations || g.Reference.NsPerOp != "21/2" || g.Early.NsPerOp != "41/2" || g.Reference.BPerOp != "8" || g.Early.AllocsPerOp != "1" {
		t.Fatal(g, e)
	}
}
func TestKILPRN07Hold(t *testing.T) {
	for _, f := range []func([]KILPRN07Pair){func(r []KILPRN07Pair) { r[0].Early.Setting.Cache = "hot" }, func(r []KILPRN07Pair) { r[0].Early.Admitted = []string{"q"} }, func(r []KILPRN07Pair) {
		r[0].Early.Measured = false
		r[0].Early.NsPerOp = 0
		r[0].Early.BPerOp = 0
		r[0].Early.AllocsPerOp = 0
	}} {
		p, r := KILPRN07Fixture()
		f(r)
		g, e := KILPRN07Audit(p, r)
		if e != nil || g.Status != "HOLD" || g.Incomparable+g.Unequal+g.Missing != 1 || g.Reference.NsPerOp != "" {
			t.Fatal(g, e)
		}
	}
}
func TestKILPRN07Invalid(t *testing.T) {
	p, r := KILPRN07Fixture()
	r[0].Early.Work.Attempted = 16
	g, e := KILPRN07Audit(p, r)
	if e == nil || !reflect.DeepEqual(g, KILPRN07Result{}) {
		t.Fatal(g, e)
	}
}
