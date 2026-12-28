package strategy

import (
	"crypto/sha256"
	"fmt"
	"math"
	"reflect"
	"testing"
)

func KILFE06digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func KILFE06fixture() (KILFE06Plan, KILFE06Evidence) {
	id := KILFE06Identity{"SYNTHETIC_OFFLINE", KILFE06digest("factor"), "dataset", "cohort", "split", "heldout", "metrics-v1", "cost-v1", "POSITIVE"}
	p := KILFE06Plan{Identity: id, FrozenAt: 1, Cutoff: 30, Windows: []KILFE06Window{{"a", 10, 15, 5}, {"b", 15, 20, 5}}, MinValid: 6, MinWindows: 2}
	e := KILFE06Evidence{Identity: id, Cutoff: 30, AvailableAt: 25, AggregateProofID: KILFE06digest("aggregate"), CostProofID: KILFE06digest("cost"), Planned: 10, Valid: 8, CostKnown: true, Windows: []KILFE06WindowReceipt{{id, "a", KILFE06digest("a"), 10, 15, 16, 5, 4}, {id, "b", KILFE06digest("b"), 15, 20, 21, 5, 4}}, Metrics: []KILFE06Metric{{"NET_IC", "CORRELATION", "MAX", true, -.2}, {"IC_UNCERTAINTY", "CORRELATION", "MIN", true, .05}, {"TEMPORAL_STABILITY", "FRACTION", "MAX", true, .8}, {"CROSS_ASSET_STABILITY", "FRACTION", "MAX", true, .7}, {"TURNOVER", "FRACTION_PER_WINDOW", "MIN", true, .1}, {"COST_SENSITIVITY", "DECLARED_BP_PER_WINDOW", "MIN", true, 2}, {"MISSINGNESS", "FRACTION", "MIN", true, .2}}}
	return p, e
}
func TestKILFE06NegativeTiesAndOrder(t *testing.T) {
	p, e := KILFE06fixture()
	before := append([]KILFE06Metric(nil), e.Metrics...)
	q := KILFE06Score(p, e)
	if !q.StructuralEligible || q.ActualVerified || len(q.Vector) != 7 || q.Planned != 10 || q.Valid != 8 || q.Vector[4].Name != "NET_IC" || q.Vector[4].Value != -.2 || !reflect.DeepEqual(before, e.Metrics) {
		t.Fatal(q)
	}
	e.Metrics[0], e.Metrics[6] = e.Metrics[6], e.Metrics[0]
	e.Windows[0], e.Windows[1] = e.Windows[1], e.Windows[0]
	r := KILFE06Score(p, e)
	if !reflect.DeepEqual(q, r) {
		t.Fatal(q, r)
	}
}
func TestKILFE06UnknownAndMissing(t *testing.T) {
	p, e := KILFE06fixture()
	e.Windows = e.Windows[:1]
	e.Valid = 4
	e.Metrics[6].Value = .6
	q := KILFE06Score(p, e)
	if q.StructuralEligible || q.Status != "UNKNOWN" || q.Valid != 4 || len(q.Vector) != 0 || len(q.Reasons) != 2 {
		t.Fatal(q)
	}
	p, e = KILFE06fixture()
	e.CostKnown = false
	e.CostProofID = ""
	q = KILFE06Score(p, e)
	if q.StructuralEligible || q.Status != "UNKNOWN" {
		t.Fatal(q)
	}
	p, e = KILFE06fixture()
	e.Metrics[0].Known = false
	e.Metrics[0].Value = 0
	q = KILFE06Score(p, e)
	if q.StructuralEligible || q.Status != "UNKNOWN" {
		t.Fatal(q)
	}
}
func TestKILFE06InvalidAndReuse(t *testing.T) {
	for _, f := range []func(*KILFE06Plan, *KILFE06Evidence){func(p *KILFE06Plan, e *KILFE06Evidence) { e.Identity.CostVersion = "other" }, func(p *KILFE06Plan, e *KILFE06Evidence) { e.Windows[0].Identity.Cohort = "wrong" }, func(p *KILFE06Plan, e *KILFE06Evidence) { e.Windows[1].ProofID = e.Windows[0].ProofID }, func(p *KILFE06Plan, e *KILFE06Evidence) { e.Windows[0].Planned = 0 }, func(p *KILFE06Plan, e *KILFE06Evidence) { e.Valid = 0 }, func(p *KILFE06Plan, e *KILFE06Evidence) { e.Metrics[6].Value = .1 }, func(p *KILFE06Plan, e *KILFE06Evidence) { e.Metrics[0].Value = math.Inf(1) }, func(p *KILFE06Plan, e *KILFE06Evidence) { e.Metrics[0].Unit = "pct" }, func(p *KILFE06Plan, e *KILFE06Evidence) { e.Metrics[0].Direction = "MIN" }, func(p *KILFE06Plan, e *KILFE06Evidence) {
		p.PriorHoldouts = []KILFE06HoldoutUse{{"dataset", "cohort", "other", "other", KILFE06digest("prev"), 9, 11}}
	}, func(p *KILFE06Plan, e *KILFE06Evidence) {
		p.PriorHoldouts = []KILFE06HoldoutUse{{"other", "other", "other", "heldout", KILFE06digest("prev"), 3, 4}}
	}, func(p *KILFE06Plan, e *KILFE06Evidence) { e.Windows[0].AvailableAt = 26 }, func(p *KILFE06Plan, e *KILFE06Evidence) { p.Windows[0].Planned = 0 }} {
		p, e := KILFE06fixture()
		f(&p, &e)
		if q := KILFE06Score(p, e); q.Status != "INVALID" || q.StructuralEligible || len(q.Vector) != 0 {
			t.Fatal(q)
		}
	}
}

func TestKILFE06ReviewerRenamedCohortReuse(t *testing.T) {
	p, e := KILFE06fixture()
	p.PriorHoldouts = []KILFE06HoldoutUse{{"dataset", "renamed-cohort", "renamed-split", "renamed-holdout", KILFE06digest("prior"), 12, 16}}
	if q := KILFE06Score(p, e); q.Status != "INVALID" || q.StructuralEligible || len(q.Reasons) != 1 || q.Reasons[0] != "HOLDOUT_REUSE" {
		t.Fatal(q)
	}
	p.PriorHoldouts[0].Start, p.PriorHoldouts[0].End = 20, 25
	if q := KILFE06Score(p, e); !q.StructuralEligible {
		t.Fatal("touching half-open windows do not overlap", q)
	}
	p.PriorHoldouts[0].Start, p.PriorHoldouts[0].End = 12, 16
	p.PriorHoldouts[0].Dataset = "different-dataset"
	if q := KILFE06Score(p, e); !q.StructuralEligible {
		t.Fatal("different declared datasets", q)
	}
}
