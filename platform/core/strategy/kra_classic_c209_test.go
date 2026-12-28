package strategy

import (
	"reflect"
	"testing"
)

func c209fixture() (C209Plan, []C209Receipt) {
	id := C209Identity{"SYNTHETIC_OFFLINE", "D", "V", "A", "venue", "source", "EUROPEAN_CASH_SETTLED_OPTION", "QUOTE_ATOMS_PER_LOT", "LOTS", "QUOTE_ATOMS", "UTC-ms"}
	p := C209Plan{id, 1, 100, 2000, []C209Case{{"a", "C1", "CALL", 10, 20, 30, 130, 1, 2}, {"b", "P1", "PUT", 40, 50, 60, 70, 2, 1}}}
	v := []C209Receipt{{id, "a", "C1", "ENTRY", 10, 10, 100, 5, true, "CALL", 130, 30}, {id, "a", "C1", "REVIEW", 20, 20, 100, 2, true, "CALL", 130, 30}, {id, "a", "C1", "SETTLEMENT", 30, 31, 100, 0, true, "CALL", 130, 30}, {id, "b", "P1", "ENTRY", 40, 40, 100, 4, true, "PUT", 70, 60}, {id, "b", "P1", "REVIEW", 50, 50, 100, 1, true, "PUT", 70, 60}, {id, "b", "P1", "SETTLEMENT", 60, 61, 10, 0, true, "PUT", 70, 60}}
	return p, v
}
func TestC209WorthlessAndRightTail(t *testing.T) {
	p, v := c209fixture()
	q, e := C209Audit(p, v)
	if e != nil || q.Eligible != 2 || q.Settled != 2 || q.Worthless != 1 || q.BestNet != 110 || q.WorstNet != -7 || q.NetSum != 103 || q.RightTailP95 != 110 || q.LeftTailP05 != -7 || q.WorthlessFraction != "1/2" || q.MeanNet != "103/2" || q.Rows[0].ExtrinsicLoss != 3 || q.ExtrinsicKnown != 2 || !q.SummaryKnown || q.TradingPermitted {
		t.Fatal(q, e)
	}
}
func TestC209UnknownPITAndCommonWorld(t *testing.T) {
	p, v := c209fixture()
	q, e := C209Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	late := v[1]
	late.AvailableAt = 21
	late.Premium = -1
	r, e := C209Audit(p, append(v, late))
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(r, e)
	}
	r, e = C209Audit(p, v[:5])
	if e != nil || r.SummaryKnown || r.UnknownSettlement != 1 || r.Worthless != 1 {
		t.Fatal(r, e)
	}
	p.Cases[1].EntryAt = 10
	v[3].At = 10
	v[3].AvailableAt = 10
	v[3].Underlying = 101
	if _, e = C209Audit(p, v); e == nil {
		t.Fatal("inconsistent same world underlying")
	}
}
func TestC209NoPerpAndInvalid(t *testing.T) {
	p, v := c209fixture()
	for _, mut := range []func(*C209Plan, []C209Receipt){func(p *C209Plan, v []C209Receipt) { p.Identity.ContractType = "PERPETUAL" }, func(p *C209Plan, v []C209Receipt) { v[2].Premium = 1 }, func(p *C209Plan, v []C209Receipt) { v[2].AvailableAt = 29 }, func(p *C209Plan, v []C209Receipt) { v[1] = v[0] }, func(p *C209Plan, v []C209Receipt) { p.Cases[1].ContractID = p.Cases[0].ContractID }} {
		p, v = c209fixture()
		mut(&p, v)
		if q, e := C209Audit(p, v); e == nil {
			t.Fatal(q)
		}
	}
}

func TestC209LateForeignAndStaleContract(t *testing.T) {
	p, v := c209fixture()
	q, e := C209Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	late := v[1]
	late.AvailableAt = 21
	late.CaseID = "foreign"
	late.Premium = -1
	r, e := C209Audit(p, append(append([]C209Receipt(nil), v...), late))
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Error("late review poisoned", r, e)
	}
	p.Cases[0].Strike++
	if _, e = C209Audit(p, v); e == nil {
		t.Error("stale contract strike accepted")
	}
}

func TestC209ContractSchemaBinding(t *testing.T) {
	for _, mut := range []func(*C209Receipt){func(v *C209Receipt) { v.Kind = "PUT" }, func(v *C209Receipt) { v.Strike++ }, func(v *C209Receipt) { v.ExpiryAt++ }} {
		p, v := c209fixture()
		mut(&v[2])
		if _, e := C209Audit(p, v); e == nil {
			t.Fatal("stale settlement contract accepted")
		}
	}
}
