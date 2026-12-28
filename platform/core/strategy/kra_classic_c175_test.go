package strategy

import (
	"reflect"
	"testing"
)

const c175Hour int64 = 3600000

func c175Fixture() (C175Plan, []C175Outcome) {
	h := c175Hour
	id := C175Identity{"SYNTHETIC_HOLDOUT", "fixture", "v1", "BTC", "venue", "source", "FIXED_NOTIONAL_BP", "cost-v1", "v1"}
	p := C175Plan{id, 23 * h, 24 * h, h, 49 * h, 24, C175Window{22 * h, 8 * h}, C175Window{6 * h, 15 * h}, C175Window{13 * h, 21 * h}, "caller synthetic fee/funding/slippage BP"}
	sha := C175PlanSHA(p)
	rows := []C175Outcome{}
	for i := 0; i < 24; i++ {
		at := p.FirstStart + int64(i)*h
		rows = append(rows, C175Outcome{id, at, at + h, "MARK", true, 10, 1, 0, 1, sha})
	}
	return p, rows
}
func TestC175UTCExclusiveOverlap(t *testing.T) {
	p, v := c175Fixture()
	before := append([]C175Outcome(nil), v...)
	q, e := EvaluateC175(p, v)
	want := [8]int{1, 8, 5, 2, 6, 0, 2, 0}
	if e != nil || q.ActualVerified || q.Known != 24 || q.Due != 24 || !reflect.DeepEqual(before, v) {
		t.Fatal(q, e)
	}
	for i, g := range q.Groups {
		if g.Expected != want[i] || g.Known != want[i] || want[i] > 0 && (g.Metrics == nil || g.Metrics.NetSumBP != int64(want[i])*8) || want[i] == 0 && g.Metrics != nil {
			t.Fatal(i, g)
		}
	}
	v[0], v[23] = v[23], v[0]
	again, e := EvaluateC175(p, v)
	if e != nil || !reflect.DeepEqual(q, again) {
		t.Fatal(again, e)
	}
}
func TestC175CutoffAndUnknown(t *testing.T) {
	p, v := c175Fixture()
	p.Cutoff = p.FirstStart + 5*p.Step
	q, e := EvaluateC175(p, v)
	want, e2 := EvaluateC175(p, v[:5])
	if e != nil || e2 != nil || !reflect.DeepEqual(q, want) || q.Pending != 19 || q.Groups[1].Metrics != nil {
		t.Fatal(q, e, e2)
	}
	p, v = c175Fixture()
	v[0].AvailableAt = p.Cutoff + 1
	v[0].GrossBP = -1 << 62
	q, e = EvaluateC175(p, v)
	want, e2 = EvaluateC175(p, v[1:])
	if e != nil || e2 != nil || !reflect.DeepEqual(q, want) || q.Groups[1].Missing != 1 {
		t.Fatal(q, e, e2)
	}
	p, v = c175Fixture()
	v[0].Status = "FAILED"
	v[0].Known = false
	v[0].GrossBP = 0
	v[0].FeeBP = 0
	v[0].SlippageBP = 0
	q, e = EvaluateC175(p, v)
	if e != nil || q.Groups[1].Failed != 1 || q.Groups[1].Metrics != nil {
		t.Fatal(q, e)
	}
}
func TestC175CallerWindowsAndBoundaries(t *testing.T) {
	p, _ := c175Fixture()
	for hour, mask := range map[int]int{0: 1, 5: 1, 6: 3, 7: 3, 8: 2, 12: 2, 13: 6, 14: 6, 15: 4, 20: 4, 21: 0, 22: 1, 23: 1} {
		at := int64(hour) * c175Hour
		if c175Mask(p, at) != mask || c175Mask(p, at+C175DayMillis) != mask {
			t.Fatal(hour, mask)
		}
	}
	// Different predeclared Asia schedule changes membership; no fixed exchange opening.
	p.Asia = C175Window{2 * c175Hour, 4 * c175Hour}
	if c175Mask(p, 0) != 0 || c175Mask(p, 2*c175Hour) != 1 {
		t.Fatal("hardcoded window")
	}
}
func TestC175RejectInvalid(t *testing.T) {
	for _, mut := range []func(*C175Plan, []C175Outcome){
		func(p *C175Plan, r []C175Outcome) { p.Asia.EndMillis++ },
		func(p *C175Plan, r []C175Outcome) { p.FrozenAt = p.FirstStart + 1 },
		func(p *C175Plan, r []C175Outcome) { r[0].Identity.CostPolicy = "foreign" },
		func(p *C175Plan, r []C175Outcome) { r[0].AvailableAt = r[0].Start },
		func(p *C175Plan, r []C175Outcome) { r[0].FeeBP = -1 },
		func(p *C175Plan, r []C175Outcome) { r[1] = r[0] },
	} {
		p, r := c175Fixture()
		mut(&p, r)
		q, e := EvaluateC175(p, r)
		if e == nil || len(q.Rows) > 0 {
			t.Fatal(q, e)
		}
	}
}

func TestC175FrozenScheduleReceiptBinding(t *testing.T) {
	p, v := c175Fixture()
	p.Asia = C175Window{2 * c175Hour, 4 * c175Hour}
	if q, e := EvaluateC175(p, v); e == nil || len(q.Rows) > 0 {
		t.Errorf("posthoc schedule accepted with old receipt")
	}
}
func TestC175CostAndCutoffIdentity(t *testing.T) {
	p, v := c175Fixture()
	sha := C175PlanSHA(p)
	p.Cutoff = p.FirstStart + 5*p.Step
	if C175PlanSHA(p) != sha {
		t.Fatal("report cutoff changed frozen SHA")
	}
	q, e := EvaluateC175(p, v)
	if e != nil || q.PlanSHA != sha || q.CostStatus != "CALLER_VARIABLE_COSTS_UNDER_FROZEN_POLICY_NOT_COMPUTED" {
		t.Fatal(q, e)
	}
	p, v = c175Fixture()
	p.CostDescription = "different interpretation"
	if q, e = EvaluateC175(p, v); e == nil || len(q.Rows) > 0 {
		t.Fatal(q, e)
	}
}
