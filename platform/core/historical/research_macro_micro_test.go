package historical

import (
	"math"
	"reflect"
	"testing"
)

func TestMMLegacyErrors(t *testing.T) {
	if _, e := MacroAverage([]Sample{{"A", 2, 1}}, []string{"A", "B"}); e == nil {
		t.Fatal("empty group fabricated")
	}
	if _, e := MicroAverage([]Sample{{"A", 2, -1}}); e == nil {
		t.Fatal("negative weight")
	}
	if _, e := MicroAverage([]Sample{{"A", 2, 0}}); e == nil {
		t.Fatal("zero denominator")
	}
	v, e := MicroAverage([]Sample{{"A", math.MaxFloat64, math.MaxFloat64}, {"B", math.MaxFloat64, math.MaxFloat64}})
	if e != nil || v != math.MaxFloat64 {
		t.Fatal(v, e)
	}
	v, e = MacroAverage([]Sample{{"A", 2, 1}, {"B", 4, 3}}, []string{"A", "B"})
	if e != nil || v != 3 {
		t.Fatal(v, e)
	}
}
func mmFixture() (MMPlan, []MMObservation) {
	p := MMPlan{Scope: "SYNTHETIC_ENGINEERING", Dataset: "d", Version: "v", Unit: "error_atom", Metric: "caller_loss", Groups: []MMGroup{{"A", []string{"a1", "a2", "a3"}}, {"B", []string{"b1"}}, {"C", nil}}}
	h := MMPlanSHA(p)
	return p, []MMObservation{{"A", "a1", h, true, 1}, {"A", "a2", h, true, 2}, {"A", "a3", h, true, 3}, {"B", "b1", h, true, 10}}
}
func TestMMUnequalGroups(t *testing.T) {
	p, v := mmFixture()
	r, e := MMCompare(p, v)
	if e != nil || r.MicroObservedMean != "4" || r.MacroDefinedGroupMean != "6" || r.CompleteMicroMean != "4" || r.CompleteMacroMean != "" || r.EmptyGroups != 1 || r.MicroObservedDenominator != 4 || r.MacroDefinedDenominator != 2 || r.Groups[2].Status != "EMPTY_UNDEFINED" || r.ActualVerified || r.TradingPermitted {
		t.Fatal(r, e)
	}
	p.Groups = p.Groups[:2]
	for i := range v {
		v[i].PlanSHA = MMPlanSHA(p)
	}
	r, e = MMCompare(p, v)
	if e != nil || r.CompleteMacroMean != "6" {
		t.Fatal(r, e)
	}
}
func TestMMPartialAndDeterministic(t *testing.T) {
	p, v := mmFixture()
	r, e := MMCompare(p, v[1:])
	if e != nil || r.Missing != 1 || r.MicroObservedMean != "5" || r.MacroDefinedGroupMean != "10" || r.CompleteMicroMean != "" || r.Groups[0].ObservedMean != "5/2" {
		t.Fatal(r, e)
	}
	cp := append([]MMObservation(nil), v...)
	r, e = MMCompare(p, v)
	q, e2 := MMCompare(p, v)
	if e != nil || e2 != nil || !reflect.DeepEqual(r, q) || !reflect.DeepEqual(cp, v) {
		t.Fatal(r, q, e, e2)
	}
	v[0].Value = math.NaN()
	if _, e = MMCompare(p, v); e == nil {
		t.Fatal("NaN")
	}
	p, v = mmFixture()
	v[0].Group = "B"
	if _, e = MMCompare(p, v); e == nil {
		t.Fatal("wrong group")
	}
}

func TestMMLegacyRoundedZeroUnderflow(t *testing.T) {
	for _, v := range []float64{math.SmallestNonzeroFloat64, -math.SmallestNonzeroFloat64} {
		s := []Sample{{"A", v, 1}, {"B", 0, 1}}
		if x, e := MicroAverage(s); e == nil {
			t.Fatal("micro silently rounded nonzero to", x)
		}
		if x, e := MacroAverage(s, []string{"A", "B"}); e == nil {
			t.Fatal("macro silently rounded nonzero to", x)
		}
	}
}

func TestMMExactSubnormalAndTrueZero(t *testing.T) {
	p := MMPlan{Scope: "SYNTHETIC_ENGINEERING", Dataset: "d", Version: "v", Unit: "atom", Metric: "loss", Groups: []MMGroup{{"A", []string{"a"}}, {"B", []string{"b"}}}}
	h := MMPlanSHA(p)
	r, e := MMCompare(p, []MMObservation{{"A", "a", h, true, math.SmallestNonzeroFloat64}, {"B", "b", h, true, 0}})
	if e != nil || r.CompleteMicroMean == "0" || r.CompleteMacroMean == "0" || r.CompleteMicroMean != r.CompleteMacroMean {
		t.Fatal(r, e)
	}
	s := []Sample{{"A", math.SmallestNonzeroFloat64, 1}, {"B", -math.SmallestNonzeroFloat64, 1}}
	if v, e := MicroAverage(s); e != nil || v != 0 {
		t.Fatal(v, e)
	}
	if v, e := MacroAverage(s, []string{"A", "B"}); e != nil || v != 0 {
		t.Fatal(v, e)
	}
}
