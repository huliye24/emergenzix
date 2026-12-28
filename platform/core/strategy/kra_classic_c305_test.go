package strategy

import (
	"reflect"
	"testing"
)

func c305Fixture() (C305Plan, []C305Tape, []C305Assessment, []C305Depth) {
	id := C305Identity{"SYNTHETIC_DEFENSIVE", "D", "V", "SYNTH", "SIM", "tape", "audit", "depth", "BASE_LOTS", "UTC-ms"}
	p := C305Plan{id, 1, 60, []C305Window{{"a", 10, 20}, {"b", 30, 40}, {"c", 50, 60}}}
	tape := []C305Tape{{id, "a", "t1", 10, 20, 21, 100}, {id, "b", "t2", 30, 40, 41, 80}, {id, "c", "t3", 50, 60, 60, 0}}
	audit := []C305Assessment{{id, "a", "a1", "t1", 10, 20, 22, 50, 20}, {id, "b", "a2", "t2", 30, 40, 42, 80, 0}, {id, "c", "a3", "t3", 50, 60, 60, 0, 0}}
	depth := []C305Depth{{id, "a", "d1", 20, 21, 1}, {id, "b", "d2", 40, 41, 2}, {id, "c", "d3", 60, 60, 0}}
	return p, tape, audit, depth
}
func TestC305ObservedCategoriesNotSecurityClaims(t *testing.T) {
	p, a, b, c := c305Fixture()
	before := append([]C305Tape(nil), a...)
	q, e := C305Audit(p, a, b, c)
	if e != nil || q.Suspected != 1 || q.CorroboratedOnly != 1 || q.EmptyTape != 1 || q.Incomplete != 1 || q.ObservedReportedLots != 180 || q.ObservedCorroboratedLots != 130 || q.ObservedSuspectedLots != 20 || q.ObservedUnclassifiedLots != 30 || q.Rows[1].RealLiquidityStatus != "UNKNOWN" || q.ActualVerified || q.TradingPermitted || !reflect.DeepEqual(before, a) {
		t.Fatal(q, e)
	}
	b[0].CorroboratedLots = 80
	q, e = C305Audit(p, a, b, c)
	if e != nil || q.Incomplete != 0 || q.Status != "COMPLETE_SYNTHETIC_EVIDENCE_CENSUS_ONLY" || q.ActualLiquidityStatus != "UNKNOWN_NO_ACTUAL_EXECUTABLE_LIQUIDITY" {
		t.Fatal(q, e)
	}
}
func TestC305MissingFutureAndEmpty(t *testing.T) {
	p, a, b, c := c305Fixture()
	p.Cutoff = 42
	q, e := C305Audit(p, a[:1], b[:1], c[:1])
	if e != nil || q.Due != 2 || q.NotDue != 1 || q.TapeKnown != 1 || q.Rows[1].Status != "UNKNOWN_INCOMPLETE" {
		t.Fatal(q, e)
	}
	a[1].AvailableAt = 43
	a[1].ReportedLots = -99
	a[1].Identity.TapeSource = "wrong"
	z, e := C305Audit(p, a, b[:1], c[:1])
	if e != nil || !reflect.DeepEqual(q, z) {
		t.Fatal(z, q, e)
	}
	p, a, b, c = c305Fixture()
	q, e = C305Audit(p, nil, nil, nil)
	if e != nil || q.Incomplete != 3 || q.CorroboratedOnly != 0 || q.ActualVerified {
		t.Fatal(q, e)
	}
}
func TestC305ReconciliationAndIdentity(t *testing.T) {
	for _, mut := range []func(*C305Plan, []C305Tape, []C305Assessment, []C305Depth){
		func(p *C305Plan, a []C305Tape, b []C305Assessment, c []C305Depth) { b[0].CorroboratedLots = 90 },
		func(p *C305Plan, a []C305Tape, b []C305Assessment, c []C305Depth) { b[0].TapeReceiptID = "other" },
		func(p *C305Plan, a []C305Tape, b []C305Assessment, c []C305Depth) { b[0].AvailableAt = 20 },
		func(p *C305Plan, a []C305Tape, b []C305Assessment, c []C305Depth) { c[0].ReceiptID = a[0].ReceiptID },
		func(p *C305Plan, a []C305Tape, b []C305Assessment, c []C305Depth) { a[0].ReportedLots = -1 },
		func(p *C305Plan, a []C305Tape, b []C305Assessment, c []C305Depth) { p.Windows[1].Start = 19 },
	} {
		p, a, b, c := c305Fixture()
		mut(&p, a, b, c)
		if q, e := C305Audit(p, a, b, c); e == nil || q.Rows != nil {
			t.Fatal(q, e)
		}
	}
}
