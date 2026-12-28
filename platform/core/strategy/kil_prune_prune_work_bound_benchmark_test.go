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

func TestKILPRN07ReviewerMedian(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("median panic: %v", r)
		}
	}()
	v := []uint64{4, 1, 3, 2}
	before := append([]uint64(nil), v...)
	if got := KILPRN07MedianOf(v); got != "5/2" || !reflect.DeepEqual(v, before) {
		t.Errorf("median=%s caller=%v", got, v)
	}
	if got := KILPRN07MedianOf(nil); got != "" {
		t.Errorf("empty median %s", got)
	}
	if got := KILPRN07MedianOf(make([]uint64, 129)); got != "" {
		t.Errorf("oversized median %s", got)
	}
}
func TestKILPRN07ReviewerCensus(t *testing.T) {
	for _, w := range []KILPRN07Work{{0, 0, 0, 0}, {2, 3, 1, 1}, {2, 2, 3, 1}, {2, 2, 1, 3}, {2, 1, 1, 1}} {
		p, r := KILPRN07Fixture()
		r[0].Early.Work = w
		g, e := KILPRN07Audit(p, r)
		if e == nil || !reflect.DeepEqual(g, KILPRN07Result{}) {
			t.Errorf("incoherent work accepted %v %+v %v", w, g, e)
		}
	}
}

func TestKILPRN07ReviewerRetainedWork(t *testing.T) {
	p, r := KILPRN07Fixture()
	r[1].Early.Setting.Cache = "hot"
	g, e := KILPRN07Audit(p, r)
	if e != nil || g.Status != "HOLD" || len(g.PairWork) != 2 {
		t.Fatal(g, e)
	}
	old := g.PairWork[0]
	r[0].Reference.Work.Attempted = 0
	if old != g.PairWork[0] || old.PairID != "1" || old.Budget != 15 || old.Reference != (KILPRN07Work{15, 14, 10, 8}) || old.Early != (KILPRN07Work{12, 9, 5, 4}) || !old.ReferenceMeasured || !old.EarlyMeasured {
		t.Fatal(old, g.PairWork)
	}
}

func TestKILPRN07ReviewerZeroAttempt(t *testing.T) {
	p, r := KILPRN07Fixture()
	for i := range r {
		r[i].Reference.Admitted = nil
		r[i].Early.Admitted = nil
		r[i].Reference.Work = KILPRN07Work{}
		r[i].Early.Work = KILPRN07Work{}
	}
	if g, e := KILPRN07Audit(p, r); e == nil || !reflect.DeepEqual(g, KILPRN07Result{}) {
		t.Errorf("measured empty execution with zero attempted accepted: %+v %v", g, e)
	}
	for i := range r {
		r[i].Reference.Work.Attempted = 1
		r[i].Early.Work.Attempted = 1
	}
	if g, e := KILPRN07Audit(p, r); e != nil || g.Status != "COMPARABLE_RECEIPTS" {
		t.Errorf("actual root evaluated, empty admitted set invalid: %+v %v", g, e)
	}
	for i := range r {
		r[i].Reference.Work.Attempted = 0
		r[i].Early.Work.Attempted = 0
		r[i].Reference.Measured = false
		r[i].Early.Measured = false
		r[i].Reference.AdmittedKnown = false
		r[i].Early.AdmittedKnown = false
		r[i].Reference.NsPerOp = 0
		r[i].Reference.BPerOp = 0
		r[i].Reference.AllocsPerOp = 0
		r[i].Early.NsPerOp = 0
		r[i].Early.BPerOp = 0
		r[i].Early.AllocsPerOp = 0
	}
	if g, e := KILPRN07Audit(p, r); e != nil || g.Status != "HOLD" || g.Missing != 2 {
		t.Errorf("explicitly unexecuted should HOLD: %+v %v", g, e)
	}
}
