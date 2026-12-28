package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
)

func KRASP08TestHash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func KRASP08Fixture() KRASP08Spec {
	h := KRASP08TestHash
	return KRASP08Spec{"SYNTHETIC_RESEARCH", h("strategy"), "FAMILY", "", 1, h("factor"), h("input"), h("combination"), h("policy"), h("availability"), h("cost"), h("research-risk"), h("evaluation"), h("acceptance"), h("authority"), 100, 200, "UTC_UNIX_MS"}
}
func KRASP08ProposalFor(a, b KRASP08Spec, fields ...string) KRASP08Proposal {
	d := KRASP08Diff(a, b)
	return KRASP08Proposal{ParentSHA: KRASP08SpecSHA(a), NewSHA: KRASP08SpecSHA(b), DiffSHA: KRASP08DiffSHA(d), OldEvidenceSHA: KRASP08TestHash("evidence"), ApprovedFields: fields, Diff: d, Hypothesis: KRASP08Hypothesis{"METRIC", "GREATER", KRASP08TestHash("comparator"), KRASP08TestHash("hypothesis"), 1}}
}
func TestKRASP08FactorAndCombination(t *testing.T) {
	a := KRASP08Fixture()
	b := a
	b.Version++
	b.ParentSHA = KRASP08SpecSHA(a)
	b.FactorSHA = KRASP08TestHash("factor2")
	p := KRASP08ProposalFor(a, b, "FACTOR")
	r, e := KRASP08Audit(a, b, p)
	if e != nil || !r.DirectComparison || r.InheritedPASS || r.ActualVerified || r.PreservedEvidenceSHA != p.OldEvidenceSHA || !reflect.DeepEqual(r.Classes, []string{"FACTOR_EDIT"}) || len(r.AffectedLayers) != 4 {
		t.Fatal(r, e)
	}
	q, e := KRASP08Audit(a, b, p)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
	p.Diff[0].New = "changed"
	if r.Changes[0].New == "changed" {
		t.Fatal("alias")
	}
	b.FactorSHA = a.FactorSHA
	b.CombinationSHA = KRASP08TestHash("combo2")
	p = KRASP08ProposalFor(a, b, "COMBINATION")
	r, e = KRASP08Audit(a, b, p)
	if e != nil || !reflect.DeepEqual(r.Classes, []string{"COMBINATION_REFIT"}) {
		t.Fatal(r, e)
	}
}
func TestKRASP08ChangedInvariants(t *testing.T) {
	a := KRASP08Fixture()
	for _, f := range []func(*KRASP08Spec){func(b *KRASP08Spec) { b.LabelMS++ }, func(b *KRASP08Spec) { b.AvailabilitySHA = KRASP08TestHash("other") }, func(b *KRASP08Spec) { b.CostSHA = KRASP08TestHash("other") }, func(b *KRASP08Spec) { b.ResearchRiskSHA = KRASP08TestHash("other") }, func(b *KRASP08Spec) { b.EvaluationSHA = KRASP08TestHash("other") }} {
		b := a
		b.Version++
		b.ParentSHA = KRASP08SpecSHA(a)
		f(&b)
		d := KRASP08Diff(a, b)
		p := KRASP08ProposalFor(a, b, d[0].Field)
		r, e := KRASP08Audit(a, b, p)
		if e != nil || r.DirectComparison || r.Status != "HOLD_NEW_PREREGISTERED_EXPERIMENT_REQUIRED" {
			t.Fatal(r, e)
		}
		p.PreregisteredExperimentSHA = KRASP08TestHash("new-experiment")
		r, e = KRASP08Audit(a, b, p)
		if e != nil || r.DirectComparison || r.InheritedPASS || r.Status != "NEW_EXPERIMENT_DECLARED_NOT_VERIFIED" {
			t.Fatal(r, e)
		}
	}
}
func TestKRASP08ForbiddenAndInvalid(t *testing.T) {
	a := KRASP08Fixture()
	b := a
	b.Version++
	b.ParentSHA = KRASP08SpecSHA(a)
	for _, f := range []func(*KRASP08Spec){func(b *KRASP08Spec) { b.RiskAuthoritySHA = KRASP08TestHash("override") }, func(b *KRASP08Spec) { b.AcceptanceSHA = KRASP08TestHash("relaxed") }} {
		v := b
		f(&v)
		d := KRASP08Diff(a, v)
		if q, e := KRASP08Audit(a, v, KRASP08ProposalFor(a, v, d[0].Field)); e == nil || q.Status != "" {
			t.Fatal(q, e)
		}
	}
	if _, e := KRASP08Audit(a, b, KRASP08ProposalFor(a, b)); e == nil {
		t.Fatal("no-op")
	}
	b.FactorSHA = KRASP08TestHash("new")
	for _, f := range []func(*KRASP08Proposal){func(p *KRASP08Proposal) { p.ParentSHA = KRASP08TestHash("stale") }, func(p *KRASP08Proposal) { p.Diff = append(p.Diff, p.Diff[0]) }, func(p *KRASP08Proposal) { p.ApprovedFields = nil }, func(p *KRASP08Proposal) { p.Hypothesis.MinDeltaAtoms = 0 }} {
		p := KRASP08ProposalFor(a, b, "FACTOR")
		f(&p)
		if _, e := KRASP08Audit(a, b, p); e == nil {
			t.Fatal("invalid proposal")
		}
	}
}
