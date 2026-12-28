package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestT900x320CrossSectionRelativeStrengthMomentum(t *testing.T) {
	data := []T900x320SymbolData{{"A", []float64{1000, 1100}}, {"B", []float64{1, 2}}, {"C", []float64{10, 11}}}
	got := T900x320CrossSectionRelativeStrengthMomentum(data, 1)
	if !reflect.DeepEqual(got, []string{"B", "A", "C"}) {
		t.Fatal(got)
	}
}
func TestT900x320CrossSectionRelativeStrengthMomentumSkip(t *testing.T) {
	for _, data := range [][]T900x320SymbolData{{{"BTC", []float64{1, 2}}}, {{"A", []float64{1, 2}}, {"B", []float64{1}}}, {{"A", []float64{1, 2}}, {"A", []float64{1, 2}}}, {{"A", []float64{1, 2}}, {"B", []float64{math.NaN(), 2}}}} {
		if got := T900x320CrossSectionRelativeStrengthMomentum(data, 1); len(got) != 0 {
			t.Fatal(got)
		}
	}
}
func c005Fixture() (C005Plan, []C005Receipt) {
	p := C005Plan{"SYNTHETIC_HOLDOUT", "data", "v1", "caller", "PRICE_TICKS", 1, 10, 20, 30, []string{"A", "B", "C", "D"}}
	h := C005PlanSHA(p)
	return p, []C005Receipt{{h, "A", 10, 10, 1000}, {h, "A", 20, 20, 1100}, {h, "B", 10, 10, 1}, {h, "B", 20, 20, 2}, {h, "C", 10, 10, 10}, {h, "C", 20, 20, 11}, {h, "D", 10, 10, 20}, {h, "D", 20, 20, 10}}
}
func TestC005CompleteExactTieAndNegative(t *testing.T) {
	p, q := c005Fixture()
	before := append([]C005Receipt(nil), q...)
	r, e := C005Evaluate(p, q)
	if e != nil || !r.Ranked || r.ActualVerified || r.Expected != 4 || r.Known != 4 || r.Rows[0].Rank != 2 || r.Rows[1].Rank != 1 || r.Rows[2].Rank != 2 || r.Rows[3].Rank != 4 || r.Rows[3].ReturnNum != -10 || r.Rows[3].ReturnDen != 20 || !reflect.DeepEqual(q, before) {
		t.Fatal(r, e)
	}
	q[0], q[7] = q[7], q[0]
	got, e := C005Evaluate(p, q)
	if e != nil || !reflect.DeepEqual(got, r) {
		t.Fatal(got, e)
	}
}
func TestC005SelectionBiasAndPIT(t *testing.T) {
	p, q := c005Fixture()
	r, e := C005Evaluate(p, q[:7])
	if e != nil || r.Ranked || r.Expected != 4 || r.Known != 3 || r.Missing != 1 || r.Rows[3].ReturnKnown || r.Status != "UNKNOWN_INCOMPLETE_UNIVERSE" {
		t.Fatal(r, e)
	}
	for _, v := range r.Rows {
		if v.RankKnown || v.Rank != 0 {
			t.Fatal("survivor rank", v)
		}
	}
	p.Cutoff = 15
	r, e = C005Evaluate(p, q)
	if e != nil || r.Ranked || r.Pending != 4 || r.Known != 0 || r.Missing != 0 {
		t.Fatal(r, e)
	}
	q[1].AvailableAt = 100
	q[1].Asset = "foreign"
	q[1].PlanSHA = "bad"
	got, e := C005Evaluate(p, q)
	if e != nil || !reflect.DeepEqual(got, r) {
		t.Fatal(got, e)
	}
	p.Cutoff = 30
	q[1].AvailableAt = 31
	r, e = C005Evaluate(p, q)
	if e != nil || r.Ranked || r.Missing != 1 || r.Known != 3 {
		t.Fatal(r, e)
	}
}
func TestC005RejectMalformedUniverseAndReceipt(t *testing.T) {
	p, q := c005Fixture()
	one := p
	one.Assets = []string{"BTC"}
	if _, e := C005Evaluate(one, nil); e == nil {
		t.Fatal("one asset")
	}
	p2 := p
	p2.Assets = []string{"A", "A"}
	if _, e := C005Evaluate(p2, nil); e == nil {
		t.Fatal("duplicate asset")
	}
	p2 = p
	p2.Dataset = string([]byte{0xff})
	if _, e := C005Evaluate(p2, nil); e == nil {
		t.Fatal("invalid UTF8")
	}
	for _, bad := range []C005Receipt{q[0], {q[0].PlanSHA, "Z", 10, 10, 1}, {q[0].PlanSHA, "A", 20, 19, 1}, {q[0].PlanSHA, "A", 20, 20, 0}, {q[0].PlanSHA, "A", 11, 11, 1}, {q[0].PlanSHA, "A", 20, 20, 1000000001}} {
		if _, e := C005Evaluate(p, append(append([]C005Receipt(nil), q[:1]...), bad)); e == nil {
			t.Fatal(bad)
		}
	}
}
