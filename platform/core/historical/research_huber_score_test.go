package historical

import (
	"math"
	"reflect"
	"testing"
)

func huberFixture() (ResearchHuberPlan, []ResearchHuberPair) {
	p := ResearchHuberPlan{"SYNTHETIC_ONLY", "fixture", "PRICE_ATOM", 2, 5}
	h := ResearchHuberPlanSHA(p)
	return p, []ResearchHuberPair{{h, 0, true, 0, 1}, {h, 1, true, 0, 2}, {h, 2, true, 0, -3}, {h, 3, false, 0, 0}}
}
func TestResearchHuberLoss(t *testing.T) {
	p, r := huberFixture()
	cp := append([]ResearchHuberPair(nil), r...)
	q, e := ResearchHuberScore(p, r)
	if e != nil || q.Sum != 6.5 || q.ExactSum != "13/2" || q.ExactMean != "13/6" || q.Quadratic != 2 || q.Linear != 1 || q.Known != 3 || q.Missing != 1 || q.ExplicitUnknown != 1 || q.Complete || !q.MeanKnown || q.ActualVerified || !reflect.DeepEqual(cp, r) {
		t.Fatal(q, e)
	}
}
func TestResearchHuberOverflow(t *testing.T) {
	p := ResearchHuberPlan{"SYNTHETIC_ONLY", "f", "U", 1, 1}
	h := ResearchHuberPlanSHA(p)
	q, e := ResearchHuberScore(p, []ResearchHuberPair{{h, 0, true, math.MaxFloat64, -math.MaxFloat64}})
	if e == nil {
		t.Fatal(q)
	}
	p.Delta = math.SmallestNonzeroFloat64
	h = ResearchHuberPlanSHA(p)
	if _, e = ResearchHuberScore(p, []ResearchHuberPair{{h, 0, true, 0, math.SmallestNonzeroFloat64}}); e == nil {
		t.Fatal("underflow")
	}
	p.Delta = -1
	if _, e = ResearchHuberScore(p, nil); e == nil {
		t.Fatal("negative delta")
	}
}
func TestResearchHuberContinuityAndInvalid(t *testing.T) {
	p, r := huberFixture()
	p.Expected = 1
	h := ResearchHuberPlanSHA(p)
	for _, a := range []float64{math.Nextafter(2, 0), 2, math.Nextafter(2, 3)} {
		q, e := ResearchHuberScore(p, []ResearchHuberPair{{h, 0, true, 0, a}})
		if e != nil || math.Abs(q.Mean-2) > 1e-14 {
			t.Fatal(q, e)
		}
	}
	p, r = huberFixture()
	r[0].Observed = math.NaN()
	if _, e := ResearchHuberScore(p, r); e == nil {
		t.Fatal("nonfinite")
	}
	p, r = huberFixture()
	q, e := ResearchHuberScore(p, r[3:])
	if e != nil || q.MeanKnown || q.Known != 0 {
		t.Fatal(q, e)
	}
	p.Delta = 1
	if _, e = ResearchHuberScore(p, r); e == nil {
		t.Fatal("relabel")
	}
}
