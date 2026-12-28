package historical

import (
	"math"
	"math/big"
	"reflect"
	"testing"
)

func TestQCLegacyReject(t *testing.T) {
	if DetectQuantileCrossing(map[float64][]float64{.25: {2, 3}, .75: {1}}) != nil {
		t.Fatal("ragged quietly truncated")
	}
	if DetectQuantileCrossing(map[float64][]float64{-1: {2}, .75: {1}}) != nil {
		t.Fatal("invalid level")
	}
	if DetectQuantileCrossing(map[float64][]float64{.25: {math.MaxFloat64}, .75: {-math.MaxFloat64}}) != nil {
		t.Fatal("overflow")
	}
	v := DetectQuantileCrossing(map[float64][]float64{.25: {2}, .5: {1}, .75: {0}})
	if len(v) != 3 || v[1].Diff != 2 {
		t.Fatal(v)
	}
	if v := DetectQuantileCrossing(map[float64][]float64{.25: {1}, .75: {1}}); v == nil || len(v) != 0 {
		t.Fatal("valid tie")
	}
}
func qcFixture() (QCPlan, []QCObservation) {
	p := QCPlan{Scope: "SYNTHETIC_ENGINEERING", Dataset: "d", Version: "v", Unit: "forecast_atom", LevelsPPM: []int{250000, 500000, 750000}, SampleIDs: []string{"a", "b"}}
	var v []QCObservation
	for i, id := range p.SampleIDs {
		for j, q := range p.LevelsPPM {
			x := float64(j)
			if i == 1 {
				x = 2 - float64(j)
			}
			v = append(v, QCObservation{id, QCPlanSHA(p), q, true, x})
		}
	}
	return p, v
}
func TestQCAllPairsAndMissing(t *testing.T) {
	p, v := qcFixture()
	r, e := QCAudit(p, v)
	if e != nil || r.KnownPairs != 6 || r.CrossingPairs != 3 || r.ObservedCrossingRate != "1/2" || r.ObservedMeanSeverity != "4/3" || r.ObservedMaxSeverity != "2" || r.Crossings[1].SampleID != "b" || r.Crossings[1].Index != 1 || r.Crossings[1].DiffExact != "2" || r.ActualVerified || r.TradingPermitted {
		t.Fatal(r, e)
	}
	v[4].Known = false
	v[4].Value = 0
	r, e = QCAudit(p, v)
	if e != nil || r.MissingPairs != 2 || r.KnownPairs != 4 || r.CrossingPairs != 1 || r.ObservedCrossingRate != "1/4" || r.CompleteRows != 1 {
		t.Fatal(r, e)
	}
}
func TestQCBoundaryAndImmutable(t *testing.T) {
	p, v := qcFixture()
	v[0].Value = math.MaxFloat64
	v[2].Value = -math.MaxFloat64
	before := append([]QCObservation(nil), v...)
	r, e := QCAudit(p, v)
	q, e2 := QCAudit(p, v)
	want := new(big.Rat).Mul(new(big.Rat).SetFloat64(math.MaxFloat64), big.NewRat(2, 1)).RatString()
	if e != nil || e2 != nil || r.ObservedMaxSeverity != want || !reflect.DeepEqual(r, q) || !reflect.DeepEqual(before, v) {
		t.Fatal(r, q, e, e2)
	}
	v[0].Value = math.NaN()
	if _, e = QCAudit(p, v); e == nil {
		t.Fatal("nonfinite")
	}
	p, v = qcFixture()
	p.LevelsPPM[0] = 500000
	if _, e = QCAudit(p, v); e == nil {
		t.Fatal("duplicate level")
	}
}
