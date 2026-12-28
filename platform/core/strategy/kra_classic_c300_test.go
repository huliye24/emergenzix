package strategy

import (
	"reflect"
	"testing"
)

func c300Fixture() (C300Plan, []C300Row) {
	id := C300Identity{"dataset", "SYNTHETIC_HOLDOUT", "BTC", "sim", "src", "sig", "exp", "risk", "candidate-strategy", "baseline-strategy", "candidate", "baseline", "cost", "BP_FIXED_SYNTHETIC_NOTIONAL"}
	p := C300Plan{Identity: id, FrozenAt: 1, Cutoff: 100, MinExpectedNetBP: 1, MaxRiskBP: 50}
	var rows []C300Row
	for i := 0; i < 4; i++ {
		sid := string(rune('a' + i))
		s := C300Slot{sid, int64(2 + 2*i), int64(3 + 2*i)}
		p.Slots = append(p.Slots, s)
		ev := func(v string) C300Evidence { return C300Evidence{sid + v, v, s.DecisionAt, s.DecisionAt, true} }
		outcome := func(strategyID, version, status string, gross, loss int64) C300Outcome {
			if status == C300Flat || status == C300NoFill {
				return C300Outcome{EvidenceID: sid + version, StrategyID: strategyID, Version: version, Status: status, Start: s.DecisionAt, End: s.EndAt, AvailableAt: s.EndAt}
			}
			return C300Outcome{sid + version, strategyID, version, status, s.DecisionAt, s.EndAt, s.EndAt, gross, 1, 1, 1, loss, 25}
		}
		r := C300Row{id, s, C300Signal{ev(id.SignalVersion), true}, C300Expectation{ev(id.ExpectationVersion), 5}, C300Risk{ev(id.RiskVersion), true, 25, 50}, outcome(id.CandidateID, id.CandidateVersion, C300Filled, 10, 0), outcome(id.BaselineID, id.BaselineVersion, C300Filled, 5, 0)}
		if i == 1 {
			r.Candidate = outcome(id.CandidateID, id.CandidateVersion, C300Failed, -2, 2)
		}
		if i == 2 {
			r.Risk.Allows = false
			r.Candidate = outcome(id.CandidateID, id.CandidateVersion, C300Flat, 0, 0)
		}
		if i == 3 {
			r.Candidate = outcome(id.CandidateID, id.CandidateVersion, C300NoFill, 0, 0)
		}
		rows = append(rows, r)
	}
	return p, rows
}
func TestC300MatchedFailureAudit(t *testing.T) {
	p, r := c300Fixture()
	old := append([]C300Row(nil), r...)
	q, e := C300AuditComparison(p, r)
	// Candidate 7,-7,0,0 vs baseline 2,2,2,2.
	if e != nil || q.Matched != 4 || !q.Complete || q.Eligible != 3 || q.Denied != 1 || q.Candidate.Failed != 1 || q.Candidate.Flat != 1 || q.Candidate.NoFill != 1 || q.Candidate.KnownGross != 8 || q.Candidate.KnownFee != 2 || q.Candidate.KnownSlippage != 2 || q.Candidate.KnownFunding != 2 || q.Candidate.KnownFailureCost != 2 || q.Candidate.FullNet != 0 || q.Candidate.FullDrawdown != 7 || q.Candidate.WorstKnownNet != -7 || q.Baseline.FullNet != 8 || q.MatchedDelta != -8 || q.ActualOOSStatus == "" || !reflect.DeepEqual(old, r) {
		t.Fatal(q, e)
	}
	r[0], r[3] = r[3], r[0]
	again, e := C300AuditComparison(p, r)
	if e != nil || !reflect.DeepEqual(q, again) {
		t.Fatal(q, again, e)
	}
}
func TestC300MissingGateRiskAndPolicy(t *testing.T) {
	p, r := c300Fixture()
	r = r[:3]
	r[0].Signal = C300Signal{}
	r[1].Risk.Allows = false
	r[1].Baseline.RiskUsedBP = 51
	q, e := C300AuditComparison(p, r)
	if e != nil || q.Missing != 1 || q.GateUnknown != 2 || q.PolicyViolations != 1 || q.BaselineRiskViolations != 1 || q.Matched != 1 || q.Complete || q.Candidate.Complete || q.Audits[1].CandidateNet != -7 || q.Audits[1].CandidateComparable || q.Audits[0].CandidateComparable {
		t.Fatal(q, e)
	}
	p, r = c300Fixture()
	r[2].Signal = C300Signal{}
	q, e = C300AuditComparison(p, r)
	if e != nil || q.Audits[2].Gate != "DENIED" || !q.Audits[2].MissingGate || !q.Audits[2].CandidateComparable {
		t.Fatal(q, e)
	}
	p, r = c300Fixture()
	r[3].Risk.Allows = false
	q, e = C300AuditComparison(p, r)
	if e != nil || q.PolicyViolations != 1 || q.Audits[3].CandidateComparable {
		t.Fatal(q, e)
	}
	p, r = c300Fixture()
	r[0].Candidate.RiskUsedBP = 26
	q, e = C300AuditComparison(p, r)
	if e != nil || q.PolicyViolations != 1 || q.Audits[0].CandidateComparable {
		t.Fatal(q, e)
	}
}
func TestC300Invalid(t *testing.T) {
	for name, f := range map[string]func(*C300Plan, []C300Row){"future gate": func(p *C300Plan, r []C300Row) { r[0].Signal.Evidence.AvailableAt++ }, "future result": func(p *C300Plan, r []C300Row) { r[0].Candidate.AvailableAt = p.Cutoff + 1 }, "negative cost": func(p *C300Plan, r []C300Row) { r[0].Baseline.Fee = -1 }, "wrong scope": func(p *C300Plan, r []C300Row) { p.Identity.Partition = "SEALED" }, "wrong window": func(p *C300Plan, r []C300Row) { r[0].Baseline.Start++ }, "risk version": func(p *C300Plan, r []C300Row) { r[0].Risk.Evidence.Version = "wrong" }, "contradictory risk": func(p *C300Plan, r []C300Row) { r[0].Risk.RequestedBP = 51 }, "duplicate evidence": func(p *C300Plan, r []C300Row) { r[1].Signal.Evidence.ID = r[0].Signal.Evidence.ID }, "wrong failure": func(p *C300Plan, r []C300Row) { r[0].Candidate.FailureCost = 1 }, "hidden outcome": func(p *C300Plan, r []C300Row) { r[0].Candidate.Status = C300Unknown }, "overlap": func(p *C300Plan, r []C300Row) { p.Slots[1].DecisionAt = p.Slots[0].DecisionAt }, "same strategy": func(p *C300Plan, r []C300Row) { p.Identity.BaselineID = p.Identity.CandidateID }, "wrong leg": func(p *C300Plan, r []C300Row) { r[0].Baseline.StrategyID = p.Identity.CandidateID }} {
		t.Run(name, func(t *testing.T) {
			p, r := c300Fixture()
			f(&p, r)
			q, e := C300AuditComparison(p, r)
			if e == nil || q.Expected != 0 {
				t.Fatal(q, e)
			}
		})
	}
}
