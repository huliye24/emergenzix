package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
)

func c110Fixture() C110Plan {
	h := sha256.Sum256([]byte("synthetic suite"))
	return C110Plan{"SYNTHETIC_STRESS_ONLY", "ABSTRACT_CASH_ATOMS", hex.EncodeToString(h[:]), 100, 0, 30, 1, 1, 2, 1, 3, 5000, []uint64{9}, []C110Stress{{"DROP", []int64{-40, -40, 100}}, {"SURGE", []int64{10, 10, 10}}}}
}
func TestC110MatchedRuinTail(t *testing.T) {
	p := c110Fixture()
	r, e := C110Audit(p)
	if e != nil || r.ExpectedPaths != 3 || r.ActualVerified || r.TradingPermitted || r.Prototype.Ruined != 1 || r.Prototype.RuinRate != "1/3" || r.Restricted.Ruined != 0 || r.Restricted.RiskTerminated != 1 || r.Restricted.EarlyTerminationRate != "1/3" {
		t.Fatal(r, e)
	}
	a, b := r.Prototype.Rows[1], r.Restricted.Rows[1]
	if a.Steps != 2 || a.FinalEquity != -64 || a.CostAtoms != 4 || a.NetChange != -164 || a.MaxDrawdown != 164 || b.Steps != 2 || b.FinalEquity != 18 || b.CostAtoms != 2 || b.NetChange != -82 || a.PathSHA != b.PathSHA || r.Prototype.WorstNet != -164 || r.Restricted.WorstNet != -82 || r.Prototype.TailCount != 2 {
		t.Fatal(r)
	}
	for i, x := range r.Prototype.Rows {
		if x.PathSHA != r.Restricted.Rows[i].PathSHA {
			t.Fatal("unpaired path")
		}
	}
}
func TestC110DeterminismAndNoResurrection(t *testing.T) {
	p := c110Fixture()
	before := append([]int64(nil), p.Stresses[0].Shocks...)
	r, e := C110Audit(p)
	q, e2 := C110Audit(p)
	if e != nil || e2 != nil || !reflect.DeepEqual(q, r) || !reflect.DeepEqual(before, p.Stresses[0].Shocks) {
		t.Fatal(q, e2)
	}
	p.Stresses[0].Shocks[2] = 900000000
	q, e = C110Audit(p)
	if e != nil || q.Prototype.Rows[1].FinalEquity != r.Prototype.Rows[1].FinalEquity || q.Restricted.Rows[1].FinalEquity != r.Restricted.Rows[1].FinalEquity || q.PlanSHA == r.PlanSHA {
		t.Fatal(q, e)
	}
}
func TestC110Invalid(t *testing.T) {
	for _, f := range []func(*C110Plan){func(p *C110Plan) { p.Seeds = append(p.Seeds, p.Seeds[0]) }, func(p *C110Plan) { p.Stresses[0].Shocks[0] = C110MaxShock + 1 }, func(p *C110Plan) { p.RestrictedUnits = p.PrototypeUnits }, func(p *C110Plan) { p.RestrictedStopAtoms = p.InitialAtoms }, func(p *C110Plan) { p.TailBP = 0 }} {
		p := c110Fixture()
		f(&p)
		if q, e := C110Audit(p); e == nil || q.ExpectedPaths != 0 {
			t.Fatal(q, e)
		}
	}
}
