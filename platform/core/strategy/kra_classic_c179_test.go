package strategy

import (
	"reflect"
	"testing"
)

func c179Fixture() (C179Plan, []C179Signal, []C179Outcome) {
	id := C179Identity{"SYNTHETIC_HOLDOUT", "fixture", "v1", "BTC", "venue", "source", "shadow", "v1", "RAW_SIMPLE_MOVE_BP"}
	p := C179Plan{id, 9, 80, 10, 2, []C179Slot{{"a", 20}, {"b", 30}, {"c", 40}, {"d", 50}, {"e", 60}, {"f", 70}}}
	sha := C179PlanSHA(p)
	s := []C179Signal{{id, "a", "REGISTERED", "LONG", 20, 21, sha}, {id, "b", "REGISTERED", "SHORT", 30, 31, sha}, {id, "c", "MISSED", "", 40, 41, sha}, {id, "d", "FAILED", "", 50, 51, sha}, {id, "e", "NO_SIGNAL", "", 60, 61, sha}, {id, "f", "REGISTERED", "LONG", 70, 71, sha}}
	o := []C179Outcome{{id, "a", C179SignalSHA(s[0]), "MARK", 30, 31, -50, 21, sha}, {id, "b", C179SignalSHA(s[1]), "MARK", 40, 41, -20, 31, sha}, {id, "f", C179SignalSHA(s[5]), "FAILED", 80, 80, 0, 71, sha}}
	return p, s, o
}
func TestC179ChronologicalFrozenCensus(t *testing.T) {
	p, s, o := c179Fixture()
	before := append([]C179Signal(nil), s...)
	q, e := EvaluateC179(p, s, o)
	if e != nil || q.ActualVerified || q.Capital != "ZERO_CAPITAL_SYNTHETIC" || q.Registered != 3 || q.Missed != 1 || q.SignalFailed != 1 || q.NoSignal != 1 || q.OutcomeKnown != 2 || q.OutcomeFailed != 1 || q.Gain != 1 || q.Loss != 1 || q.Rows[1].DirectionalMoveBP != 20 || !reflect.DeepEqual(s, before) {
		t.Fatal(q, e)
	}
	s[0], s[5] = s[5], s[0]
	o[0], o[2] = o[2], o[0]
	other, e := EvaluateC179(p, s, o)
	if e != nil || !reflect.DeepEqual(q, other) {
		t.Fatal(other, e)
	}
}
func TestC179CutoffPendingAndOmission(t *testing.T) {
	p, s, o := c179Fixture()
	p.Cutoff = 25
	q, e := EvaluateC179(p, s, o)
	want, e2 := EvaluateC179(p, s[:1], nil)
	if e != nil || e2 != nil || !reflect.DeepEqual(q, want) || q.Registered != 1 || q.OutcomePending != 1 || q.NotDue != 5 {
		t.Fatal(q, e, e2)
	}
	p, s, o = c179Fixture()
	o[0].AvailableAt = 81
	o[0].Status = "invalid"
	q, e = EvaluateC179(p, s, o)
	want, e2 = EvaluateC179(p, s, o[1:])
	if e != nil || e2 != nil || !reflect.DeepEqual(q, want) || q.OutcomeUnknown != 1 {
		t.Fatal(q, e, e2)
	}
}
func TestC179RejectDuplicateAndUnbound(t *testing.T) {
	for _, mut := range []func(*C179Plan, []C179Signal, []C179Outcome){
		func(p *C179Plan, s []C179Signal, o []C179Outcome) { s[1] = s[0] },
		func(p *C179Plan, s []C179Signal, o []C179Outcome) { p.RegistrationLag++ },
		func(p *C179Plan, s []C179Signal, o []C179Outcome) { o[0].PlanSHA = "foreign" },
		func(p *C179Plan, s []C179Signal, o []C179Outcome) {
			o[0].ID = "c"
			o[0].EventAt = 50
			o[0].AvailableAt = 51
		},
		func(p *C179Plan, s []C179Signal, o []C179Outcome) { s[0].RegisteredAt = 30 },
		func(p *C179Plan, s []C179Signal, o []C179Outcome) { s[0].Identity.RuleVersion = "v2" },
		func(p *C179Plan, s []C179Signal, o []C179Outcome) { o[0].EventAt = 20 },
		func(p *C179Plan, s []C179Signal, o []C179Outcome) { o[0].RawMoveBP = -10001 },
	} {
		p, s, o := c179Fixture()
		mut(&p, s, o)
		q, e := EvaluateC179(p, s, o)
		if e == nil || len(q.Rows) > 0 {
			t.Fatal(q, e)
		}
	}
}
func TestC179LateAndMissingNotInvented(t *testing.T) {
	p, s, o := c179Fixture()
	s[0].RegisteredAt = 23
	q, e := EvaluateC179(p, s, o[1:])
	if e != nil || q.LateRegistration != 1 || q.Missed != 1 || q.Rows[0].RegistrationStatus != "LATE" {
		t.Fatal(q, e)
	}
	p, s, o = c179Fixture()
	q, e = EvaluateC179(p, s[1:], o[1:])
	if e != nil || q.UnknownRegistration != 1 || q.Missed != 1 {
		t.Fatal(q, e)
	}
}

func TestC179MarkStartAndPendingRegistration(t *testing.T) {
	p, s, o := c179Fixture()
	o[0].MarkStartAt = s[0].EventAt
	if q, e := EvaluateC179(p, s, o); e == nil || len(q.Rows) > 0 {
		t.Errorf("mark begins before registration")
	}
	p, s, o = c179Fixture()
	p.Cutoff = s[0].EventAt
	q, e := EvaluateC179(p, s, o)
	if e != nil || q.Rows[0].RegistrationStatus != "PENDING_REGISTRATION" || q.UnknownRegistration != 0 || q.PendingRegistration != 1 {
		t.Errorf("not-yet-due registration marked unknown: %+v %v", q, e)
	}
}
func TestC179MarkStartBindingDeadline(t *testing.T) {
	p, s, o := c179Fixture()
	q, e := EvaluateC179(p, s, o)
	if e != nil || q.Rows[0].MarkStartAt != s[0].RegisteredAt {
		t.Fatal(q, e)
	}
	for _, at := range []int64{20, 22, 30} {
		p, s, o = c179Fixture()
		o[0].MarkStartAt = at
		if q, e = EvaluateC179(p, s, o); e == nil || len(q.Rows) > 0 {
			t.Fatal(at, q, e)
		}
	}
	p, s, o = c179Fixture()
	p.Cutoff = 22
	q, e = EvaluateC179(p, s[1:], nil)
	if e != nil || q.UnknownRegistration != 1 || q.PendingRegistration != 0 || q.Rows[0].RegistrationStatus != "UNKNOWN" {
		t.Fatal(q, e)
	}
}

func TestC179ReportAsOfCutoff(t *testing.T) {
	p, s, o := c179Fixture()
	p.Cutoff = 23
	a, e := EvaluateC179(p, s, o)
	p.Cutoff = 24
	b, e2 := EvaluateC179(p, s, o)
	if e != nil || e2 != nil || a.PlanSHA != b.PlanSHA || a.OutcomePending != b.OutcomePending || reflect.DeepEqual(a, b) {
		t.Fatal("distinct as-of reports must expose their cutoff", a, b, e, e2)
	}
	if a.Cutoff != 23 || b.Cutoff != 24 {
		t.Fatal("as-of cutoff not exactly retained", a.Cutoff, b.Cutoff)
	}
}
