package strategy

import (
	"reflect"
	"testing"
)

func c176Fixture() (C176Plan, []C176Trial) {
	id := C176Identity{"SYNTHETIC_ENGINEERING", "D", "V", "S", "M", "BASIS_POINTS", "UTC_UNIX_MS"}
	p := C176Plan{id, 9, 30, 20, 10, 80, 3, 50, 110, 100, 5, 10}
	v := []C176Trial{}
	for i, n := range []int64{100, -100, 30} {
		d := p.FirstDecision + int64(i)*p.Step
		v = append(v, C176Trial{id, d, d, d, true, -70, d + 10, d + 10, true, n})
	}
	return p, v
}
func TestC176MatchedNegativeAndCost(t *testing.T) {
	p, v := c176Fixture()
	before := append([]C176Trial(nil), v...)
	r, e := C176Audit(p, v)
	if e != nil || r.Eligible != 3 || r.Known != 3 || !r.Rebound.Known || r.Rebound.TotalBP != 15 || r.Continuation.TotalBP != -60 || r.Rebound.MaxDrawdownBP != 105 || r.Rebound.WorstBP != -105 || r.Continuation.MaxDrawdownBP != 110 || r.Flat.TotalBP != 0 || r.TradingPermitted || !reflect.DeepEqual(before, v) {
		t.Fatal(r, e)
	}
	v[2].PriorChangeBP = 0
	r, e = C176Audit(p, v)
	if e != nil || r.Ineligible != 1 || r.Eligible != 2 || r.Rebound.TotalBP != -10 || r.Rows[2].ReboundBP != 0 || r.Rows[2].ContinuationBP != 0 {
		t.Fatal(r, e)
	}
}
func TestC176MissingFutureAndMatchedDenominator(t *testing.T) {
	p, v := c176Fixture()
	v[1].OutcomeAvailableAt = p.Cutoff + 1
	v[1].CommonReturnBP = 999999
	a, e := C176Audit(p, v)
	if e != nil || a.Known != 2 || a.Eligible != 3 || a.Unknown != 1 || a.Rebound.Known || a.Continuation.Known {
		t.Fatal(a, e)
	}
	v[1].OutcomeKnown = false
	v[1].OutcomeAt = 0
	v[1].OutcomeAvailableAt = 0
	v[1].CommonReturnBP = 0
	b, e := C176Audit(p, v)
	if e != nil || !reflect.DeepEqual(a, b) {
		t.Fatal(a, b, e)
	}
	p, v = c176Fixture()
	p.Cutoff = 60
	r, e := C176Audit(p, v)
	if e != nil || r.Due != 2 || r.NotDue != 1 || r.Unknown != 0 || r.Rebound.Known {
		t.Fatal(r, e)
	}
}
func TestC176RejectInvalid(t *testing.T) {
	p, v := c176Fixture()
	p.RiskBudgetBP = 109
	if _, e := C176Audit(p, v); e == nil {
		t.Fatal("unequal risk")
	}
	p, v = c176Fixture()
	v[0].CommonReturnBP = 101
	if _, e := C176Audit(p, v); e == nil {
		t.Fatal("envelope breach")
	}
	p, v = c176Fixture()
	v[0].PriorAvailableAt--
	if _, e := C176Audit(p, v); e == nil {
		t.Fatal("early")
	}
	p, v = c176Fixture()
	v[0].OutcomeAvailableAt--
	if _, e := C176Audit(p, v); e == nil {
		t.Fatal("outcome before horizon")
	}
	p, v = c176Fixture()
	v[0].Identity.Version = "bad"
	if _, e := C176Audit(p, v); e == nil {
		t.Fatal("bad identity")
	}
	p, v = c176Fixture()
	if _, e := C176Audit(p, append(v, v[0])); e == nil {
		t.Fatal("duplicate")
	}
}
