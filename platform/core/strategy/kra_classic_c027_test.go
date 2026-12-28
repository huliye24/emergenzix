package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"reflect"
	"testing"
)

func TestT900x341C027AbstainWithoutTurnover(t *testing.T) {
	b := []domain.Bar{{Instrument: "BTC", High: 10, Low: 8, Close: 9, Volume: 2}, {Instrument: "BTC", High: 12, Low: 10, Close: 11, Volume: 3}}
	r, e := T900x341C027VWAPDeviation(b, .05)
	if e != nil || r.Status != "UNKNOWN_TURNOVER_REQUIRED" || r.Signal != "" || r.VWAP != 0 || r.N != 2 {
		t.Fatal(r, e)
	}
}
func c027Fixture() (C027Plan, []C027Receipt) {
	p := C027Plan{"SYNTHETIC_HOLDOUT", "data", "v1", "caller", "BTC", "venue", "PRICE_TICKS_QUANTITY_ATOMS_QUOTE_TURNOVER", 1, 10, 10, 50, 100000, 5, 1}
	h := C027PlanSHA(p)
	return p, []C027Receipt{{h, 0, 10, 10, 2, 200, 120}, {h, 1, 20, 20, 3, 270, 105}, {h, 2, 30, 30, 0, 0, 84}, {h, 3, 40, 40, 1, 100, 90}, {h, 4, 50, 50, 1, 100, 90}}
}
func TestC027ExactTurnoverAndFixedAnchor(t *testing.T) {
	p, q := c027Fixture()
	before := append([]C027Receipt(nil), q...)
	r, e := C027Evaluate(p, q)
	if e != nil || r.Expected != 4 || r.KnownDecisions != 4 || r.ActualVerified || r.Rows[0].VWAPNum != 200 || r.Rows[0].VWAPDen != 2 || r.Rows[0].DeviationNum != 40 || r.Rows[0].DeviationDen != 200 || r.Rows[0].Outcome != "TOWARD_FIXED_ANCHOR" || r.Rows[1].VWAPNum != 470 || r.Rows[1].VWAPDen != 5 || r.Rows[2].Hypothesis != "LONG_REVERSION_HYPOTHESIS" || r.Rows[2].Outcome != "TOWARD_FIXED_ANCHOR" || r.Short != 2 || r.Long != 1 || r.Flat != 1 || !reflect.DeepEqual(q, before) {
		t.Fatal(r, e)
	}
	q[0], q[4] = q[4], q[0]
	again, e := C027Evaluate(p, q)
	if e != nil || !reflect.DeepEqual(r, again) {
		t.Fatal(again, e)
	}
}
func TestC027LatePrefixDoesNotRewrite(t *testing.T) {
	p, q := c027Fixture()
	q[0].AvailableAt = 25
	r, e := C027Evaluate(p, q)
	if e != nil || r.Rows[0].VWAPKnown || r.Rows[1].VWAPKnown || !r.Rows[2].VWAPKnown || r.KnownDecisions != 2 || r.UnknownDecisions != 2 {
		t.Fatal(r, e)
	}
	p.Cutoff = 20
	r, e = C027Evaluate(p, q)
	if e != nil || r.UnknownDecisions != 2 || r.PendingDecisions != 2 {
		t.Fatal(r, e)
	}
	p, q = c027Fixture()
	p.Cutoff = 15
	r, e = C027Evaluate(p, q)
	if e != nil || r.OutcomePending != 1 || r.PendingDecisions != 3 || r.KnownDecisions != 1 {
		t.Fatal(r, e)
	}
	bad := q[4]
	bad.PlanSHA = "foreign"
	bad.Slot = -1
	got, e := C027Evaluate(p, append(append([]C027Receipt(nil), q...), bad))
	if e != nil || !reflect.DeepEqual(r, got) {
		t.Fatal(got, e)
	}
}
func TestC027MissingBoundsAndThresholdTie(t *testing.T) {
	p, q := c027Fixture()
	r, e := C027Evaluate(p, q[:1])
	if e != nil || r.OutcomeMissing != 1 || r.UnknownDecisions != 3 || r.Rows[1].VWAPKnown {
		t.Fatal(r, e)
	}
	q[0].MarkTicks = 110
	r, e = C027Evaluate(p, q)
	if e != nil || r.Rows[0].Hypothesis != "FLAT" {
		t.Fatal(r, e)
	}
	q[0].Volume = 0
	q[0].QuoteTurnover = 0
	r, e = C027Evaluate(p, q)
	if e != nil || r.Rows[0].VWAPKnown {
		t.Fatal(r, e)
	}
	p, q = c027Fixture()
	for _, bad := range []C027Receipt{q[0], {q[0].PlanSHA, 1, 20, 19, 1, 1, 1}, {q[0].PlanSHA, 1, 20, 20, 0, 1, 1}, {q[0].PlanSHA, 1, 20, 20, 1, 1000000001, 1}, {q[0].PlanSHA, 1, 20, 20, 1, 1, 0}} {
		if _, e := C027Evaluate(p, append(append([]C027Receipt(nil), q[:1]...), bad)); e == nil {
			t.Fatal(bad)
		}
	}
}
