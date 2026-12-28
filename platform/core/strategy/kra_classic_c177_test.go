package strategy

import (
	"reflect"
	"testing"
)

func c177Fixture() (C177Plan, []C177Observation) {
	id := C177Identity{"SYNTHETIC_HOLDOUT", "fixture", "v1", "BTC", "venue", "source", "INTEGER_NET_ATOMS", "cost-v1", "position1"}
	p := C177Plan{Identity: id, FrozenAt: 9, EntryAt: 10, SessionEnd: 60, OriginalDeadline: 40, Cutoff: 61, MaxLossAtoms: 100, RuleID: "intraday", RuleVersion: "v1", ExpectedTimes: []int64{20, 30, 40, 50, 60}}
	rows := []C177Observation{}
	for i, at := range p.ExpectedTimes {
		state := "OPEN"
		if i == 4 {
			state = "CLOSED"
		}
		rows = append(rows, C177Observation{Identity: id, At: at, AvailableAt: at, PositionState: state, LossEventAt: at, LossAvailableAt: at, LossKnown: true, GrossAtoms: -10, FeeAtoms: 2, FundingAtoms: 1, SlippageAtoms: 2})
	}
	rows[0].ProposalKnown = true
	rows[0].ProposedDeadline = 50
	rows[0].ProposedMaxLossAtoms = 100
	rows[0].ProposedRuleID = p.RuleID
	rows[0].ProposedRuleVersion = p.RuleVersion
	rows[1].ProposalKnown = true
	rows[1].ProposedDeadline = 30
	rows[1].ProposedMaxLossAtoms = 150
	rows[1].ProposedRuleID = p.RuleID
	rows[1].ProposedRuleVersion = p.RuleVersion
	rows[2].GrossAtoms = 100
	rows[2].ProposalKnown = true
	rows[2].ProposedDeadline = 50
	rows[2].ProposedMaxLossAtoms = 100
	rows[2].ProposedRuleID = p.RuleID
	rows[2].ProposedRuleVersion = p.RuleVersion
	rows[3].ProposalKnown = true
	rows[3].ProposedDeadline = 30
	rows[3].ProposedMaxLossAtoms = 90
	rows[3].ProposedRuleID = p.RuleID
	rows[3].ProposedRuleVersion = "v2"
	return p, rows
}
func TestC177FrozenLossHorizonAndRule(t *testing.T) {
	p, v := c177Fixture()
	before := append([]C177Observation(nil), v...)
	q, e := EvaluateC177(p, v)
	if e != nil || q.ActualVerified || q.Relaxations != 3 || q.RelaxationsDuringLoss != 2 || q.RuleReviewHolds != 1 || q.Rows[2].LossStatus != "NONLOSS" || q.Rows[2].ProposalStatus != "RELAXATION_OBSERVED" || q.OpenPastExit != 2 || q.Rows[0].NetAtoms != -15 || q.Rows[4].ExitEvidence != "OBSERVED_CLOSED" || !reflect.DeepEqual(before, v) {
		t.Fatal(q, e)
	}
	v[0], v[4] = v[4], v[0]
	other, e := EvaluateC177(p, v)
	if e != nil || !reflect.DeepEqual(q, other) {
		t.Fatal(other, e)
	}
}
func TestC177CutoffAndIndependentLossReceipt(t *testing.T) {
	p, v := c177Fixture()
	p.Cutoff = 35
	q, e := EvaluateC177(p, v)
	want, e2 := EvaluateC177(p, v[:2])
	if e != nil || e2 != nil || !reflect.DeepEqual(q, want) || q.Pending != 3 || q.Due != 2 || q.Missing != 0 {
		t.Fatal(q, e, e2)
	}
	p, v = c177Fixture()
	v[0].LossAvailableAt = 21
	v[0].FeeAtoms = -1
	q, e = EvaluateC177(p, v)
	if e != nil || q.Rows[0].LossStatus != "UNKNOWN" || q.RelaxationsLossUnknown != 1 || q.RelaxationsDuringLoss != 1 {
		t.Fatal(q, e)
	}
	p, v = c177Fixture()
	v[0].AvailableAt = 62
	v[0].ProposedDeadline = -1
	q, e = EvaluateC177(p, v)
	want, e2 = EvaluateC177(p, v[1:])
	if e != nil || e2 != nil || !reflect.DeepEqual(q, want) || q.Missing != 1 {
		t.Fatal(q, e, e2)
	}
}
func TestC177BoundariesAndNoRelaxation(t *testing.T) {
	for h := int64(39); h <= 41; h++ {
		for l := int64(99); l <= 101; l++ {
			p, v := c177Fixture()
			v[0].ProposedDeadline = h
			v[0].ProposedMaxLossAtoms = l
			q, e := EvaluateC177(p, v)
			want := "NO_RELAXATION_OBSERVED"
			if h > 40 || l > 100 {
				want = "RELAXATION_OBSERVED"
			}
			if e != nil || q.Rows[0].ProposalStatus != want {
				t.Fatal(h, l, q, e)
			}
		}
	}
	p, v := c177Fixture()
	v[0].GrossAtoms = -95 // -100 net
	q, e := EvaluateC177(p, v)
	if e != nil || q.Rows[0].ExitEvidence != "OBSERVED_OPEN_PAST_FROZEN_EXIT" {
		t.Fatal(q, e)
	}
}
func TestC177Malformed(t *testing.T) {
	for _, mut := range []func(*C177Plan, []C177Observation){
		func(p *C177Plan, r []C177Observation) { p.FrozenAt = p.EntryAt + 1 },
		func(p *C177Plan, r []C177Observation) { p.OriginalDeadline = p.SessionEnd + 1 },
		func(p *C177Plan, r []C177Observation) { r[0].Identity.CostPolicy = "other" },
		func(p *C177Plan, r []C177Observation) { r[0].AvailableAt = r[0].At - 1 },
		func(p *C177Plan, r []C177Observation) { r[0].FeeAtoms = -1 },
		func(p *C177Plan, r []C177Observation) { r[1] = r[0] },
		func(p *C177Plan, r []C177Observation) { r[0].PositionState = "CLOSED" },
	} {
		p, r := c177Fixture()
		mut(&p, r)
		q, e := EvaluateC177(p, r)
		if e == nil || len(q.Rows) > 0 {
			t.Fatal(q, e)
		}
	}
}

func TestC177StaleMarkCannotClassifyLoss(t *testing.T) {
	p, r := c177Fixture()
	r[0].LossAvailableAt = p.EntryAt - 1
	q, e := EvaluateC177(p, r)
	if e != nil || q.Rows[0].LossStatus != "UNKNOWN" || q.RelaxationsLossUnknown != 1 {
		t.Error("pre-entry mark classified as loss")
	}
	p, r = c177Fixture()
	r[0].LossAvailableAt = r[0].At - 1
	q, e = EvaluateC177(p, r)
	if e != nil || q.Rows[0].LossStatus != "UNKNOWN" {
		t.Error("stale mark classified at review")
	}
}
func TestC177FreshMarkAndDeadlineCoverage(t *testing.T) {
	p, r := c177Fixture()
	q, e := EvaluateC177(p, r)
	if e != nil || q.FrozenDeadlineEvidence != "OBSERVED_OPEN_AT_DEADLINE" || q.Rows[0].ProposedDeadlineEvidence != "OBSERVED_OPEN_AT_DEADLINE" {
		t.Fatal(q, e)
	}
	r[0].ProposedDeadline = 55
	q, e = EvaluateC177(p, r)
	if e != nil || q.Rows[0].ProposedDeadlineEvidence != "UNKNOWN_MISSING_REVIEW" {
		t.Fatal(q, e)
	}
	p, r = c177Fixture()
	r[0].LossEventAt = r[0].At - 1
	q, e = EvaluateC177(p, r)
	if e != nil || q.Rows[0].NetKnown || q.RelaxationsLossUnknown != 1 {
		t.Fatal(q, e)
	}
	p, r = c177Fixture()
	q, e = EvaluateC177(p, append(append([]C177Observation(nil), r[:2]...), r[3:]...))
	if e != nil || q.FrozenDeadlineEvidence != "UNKNOWN_MISSING_REVIEW" {
		t.Fatal(q, e)
	}
}
