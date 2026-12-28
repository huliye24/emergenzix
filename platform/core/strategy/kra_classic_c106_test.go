package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
)

func c106Hash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func c106Fixture() (C106Plan, []C106Receipt) {
	h := c106Hash
	p := C106Plan{C106Identity{"SYNTHETIC_STRESS_ONLY", h("dataset"), h("world"), h("cost"), "ABSTRACT_CASH_ATOMS", "UTC_UNIX_MS"}, 10, 20, 10, 40, 100, 100, 2, 1, 2}
	var r []C106Receipt
	for i, vals := range [][6]int64{{80, 120, 80, 160, 40, 60}, {50, 100, 50, 200, 20, 50}} {
		at := 20 + int64(i)*10
		for j, id := range []string{"FIXED_CONSTRAINT", "UNCONSTRAINED_STRESS", "CONTRACTED_CONTROL"} {
			r = append(r, C106Receipt{p.Identity, C106PlanSHA(p), id, at, at + 1, vals[j*2], vals[j*2+1], 1, 2, 3, true})
		}
	}
	return p, r
}
func TestC106DriftAndMatchedControls(t *testing.T) {
	p, v := c106Fixture()
	before := append([]C106Receipt(nil), v...)
	r, e := C106Audit(p, v)
	if e != nil || r.Status != "COMPLETE_SYNTHETIC_PRESSURE_COMPARISON" || r.MatchedPositiveEquitySlots != 2 || r.TradingPermitted || r.ActualVerified || !reflect.DeepEqual(before, v) {
		t.Fatal(r, e)
	}
	a, b, c := r.Arms[0], r.Arms[1], r.Arms[2]
	if a.Rows[0].Leverage != "3/2" || a.MaxLeverage != "2" || a.CeilingBreaches != 0 || b.MaxLeverage != "4" || b.CeilingBreaches != 1 || c.MaxLeverage != "5/2" || c.MaxPositiveDrift != "3/2" || c.CeilingBreaches != 1 || c.TotalVisibleCostAtoms != 12 || c.MaxCheckpointDrawdownAtoms != 80 {
		t.Fatal(r)
	}
	if r.ContractionAboveUnbounded != 0 {
		t.Fatal(r)
	}
}
func TestC106MissingNonpositiveAndPIT(t *testing.T) {
	p, v := c106Fixture()
	v[1].EquityAtoms = 0
	r, e := C106Audit(p, v)
	if e != nil || r.Arms[1].NonpositiveEquity != 1 || r.Arms[1].Rows[0].Known || r.Arms[1].Rows[0].Leverage != "" || r.MatchedPositiveEquitySlots != 1 || r.Arms[1].FullCoverage {
		t.Fatal(r, e)
	}
	v[2].AvailableAt = p.Cutoff + 1
	v[2].GrossNotionalAtoms = -1
	r, e = C106Audit(p, v)
	q, e2 := C106Audit(p, append(append([]C106Receipt(nil), v[:2]...), v[3:]...))
	if e != nil || e2 != nil || !reflect.DeepEqual(q, r) || r.Arms[2].Missing != 1 {
		t.Fatal(r, q, e, e2)
	}
	p.Cutoff = 25
	r, e = C106Audit(p, v)
	if e != nil || r.DueSlots != 1 || r.Arms[0].NotDue != 1 || r.Arms[0].Missing != 0 {
		t.Fatal(r, e)
	}
}
func TestC106Invalid(t *testing.T) {
	for _, f := range []func(*C106Plan, []C106Receipt){func(p *C106Plan, v []C106Receipt) { p.CeilingDenominator = 0 }, func(p *C106Plan, v []C106Receipt) { v[0].AvailableAt = v[0].End - 1 }, func(p *C106Plan, v []C106Receipt) { v[0].GrossNotionalAtoms = -1 }, func(p *C106Plan, v []C106Receipt) { v[0].FundingCostAtoms = -1 }, func(p *C106Plan, v []C106Receipt) { v[0].Identity.WorldSHA = c106Hash("foreign") }} {
		p, v := c106Fixture()
		f(&p, v)
		if q, e := C106Audit(p, v); e == nil || q.ExpectedSlots != 0 {
			t.Fatal(q, e)
		}
	}
	p, v := c106Fixture()
	if _, e := C106Audit(p, append(v, v[0])); e == nil {
		t.Fatal("duplicate")
	}
}
