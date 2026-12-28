package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestC302LegacyUnknown(t *testing.T) {
	if !math.IsNaN(Confidence([]string{"SYNTH_A", "SYNTH_B"})) {
		t.Fatal("identifiers alone asserted confidence")
	}
}
func c302Fixture() (C302Plan, []C302Evidence) {
	p := C302Plan{Scope: "SYNTHETIC_ENGINEERING", Dataset: "d", Version: "v", Unit: "UTC_UNIX_MS", Split: "SYNTHETIC_DEV", AbstractPairID: "SYNTH_PAIR", FrozenAt: 1, Cutoff: 20, Expected: []C302Expected{{"SYNTH_1", "SYNTH_S", "TIMING_ONLY", 10}, {"SYNTH_2", "SYNTH_S", "CONTEXT_ASSERTION", 11}, {"SYNTH_3", "SYNTH_T", "CONTEXT_ASSERTION", 12}}}
	v := []C302Evidence{}
	for _, w := range p.Expected {
		x := C302Evidence{ID: w.ID, PlanSHA: C302PlanSHA(p), Source: w.Source, Category: w.Category, At: w.At, AvailableAt: w.At, Known: true, Supports: true}
		x.ReceiptSHA = C302ReceiptSHA(x)
		v = append(v, x)
	}
	return p, v
}
func TestC302GradeNoAttribution(t *testing.T) {
	p, v := c302Fixture()
	r, e := C302Audit(p, v)
	if e != nil || r.EvidenceGrade != "MULTI_SOURCE_CALLER_ASSERTIONS_UNVERIFIED" || r.AttributionStatus != "UNKNOWN_NO_CONTROL_OR_PERSON_INFERENCE" || r.ActualVerified || r.TradingPermitted {
		t.Fatal(r, e)
	}
	for i := 1; i < len(v); i++ {
		v[i].Supports = false
		v[i].ReceiptSHA = C302ReceiptSHA(v[i])
	}
	r, e = C302Audit(p, v)
	if e != nil || r.EvidenceGrade != "WEAK_ABSTRACT_EVIDENCE" || r.TimingSupport != 1 {
		t.Fatal(r, e)
	}
	v[1].Contradicts = true
	v[1].ReceiptSHA = C302ReceiptSHA(v[1])
	r, e = C302Audit(p, v)
	if e != nil || r.EvidenceGrade != "CONFLICTED_ABSTRACT_EVIDENCE" {
		t.Fatal(r, e)
	}
}
func TestC302MissingAndBound(t *testing.T) {
	p, v := c302Fixture()
	r, e := C302Audit(p, v[:2])
	if e != nil || r.Missing != 1 || r.EvidenceGrade != "UNKNOWN_INCOMPLETE" {
		t.Fatal(r, e)
	}
	v[2].AvailableAt = 21
	v[2].Source = "bad"
	q, e := C302Audit(p, v)
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(r, q, e)
	}
	p, v = c302Fixture()
	v[0].Supports = false
	if _, e = C302Audit(p, v); e == nil {
		t.Fatal("stale receipt")
	}
	p, v = c302Fixture()
	p.AbstractPairID = "external"
	if _, e = C302Audit(p, v); e == nil {
		t.Fatal("non-abstract identity")
	}
}
func TestC302NoMutationAndSameSource(t *testing.T) {
	p, v := c302Fixture()
	p.Expected[2].Source = p.Expected[1].Source
	v[2].Source = p.Expected[2].Source
	for i := range v {
		v[i].PlanSHA = C302PlanSHA(p)
		v[i].ReceiptSHA = C302ReceiptSHA(v[i])
	}
	before := append([]C302Evidence(nil), v...)
	r, e := C302Audit(p, v)
	q, e2 := C302Audit(p, v)
	if e != nil || e2 != nil || r.EvidenceGrade != "WEAK_ABSTRACT_EVIDENCE" || !reflect.DeepEqual(r, q) || !reflect.DeepEqual(v, before) {
		t.Fatal(r, q, e, e2)
	}
}
