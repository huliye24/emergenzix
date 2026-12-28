package strategy

import (
	"math"
	"reflect"
	"testing"
)

func c017Close(a, b float64) bool { return math.Abs(a-b) < 1e-8 }
func TestT900x332RiskParityWeights_Diagonal(t *testing.T) {
	cov := [][]float64{{1, 0}, {0, 4}}
	w, e := T900x332RiskParityWeights(cov)
	if e != nil || len(w) != 2 || !c017Close(w[0], 2.0/3) || !c017Close(w[1], 1.0/3) {
		t.Fatal(w, e)
	}
}
func TestT900x332RiskParityWeights_OffDiagonal(t *testing.T) {
	for _, rho := range []float64{-0.4, 0, 0.2, 0.8} {
		vol := []float64{1, 2, 4}
		cov := make([][]float64, 3)
		for i := range cov {
			cov[i] = make([]float64, 3)
			for j := range cov[i] {
				corr := rho
				if i == j {
					corr = 1
				}
				cov[i][j] = corr * vol[i] * vol[j]
			}
		}
		w, e := T900x332RiskParityWeights(cov)
		if e != nil {
			t.Fatal(rho, e)
		}
		for i, expected := range []float64{4.0 / 7, 2.0 / 7, 1.0 / 7} {
			if !c017Close(w[i], expected) {
				t.Fatal(rho, w)
			}
		}
	}
}
func TestT900x332RiskParityWeights_Reject(t *testing.T) {
	for _, c := range [][][]float64{nil, {{1}}, {{1, 0, 0}, {0, 1, 0}}, {{1, 2}, {2, 4}}, {{1, 2}, {2, 1}}, {{1, 0}, {1, 1}}, {{math.NaN(), 0}, {0, 1}}, {{1, 0}, {0, math.Inf(1)}}, {{1, 0}, {0, 0}}, {{1, 0}, {0, 1e-11}}, {{1, 1 - 1e-13}, {1 - 1e-13, 1}}} {
		if w, e := T900x332RiskParityWeights(c); e == nil {
			t.Fatal(c, w)
		}
	}
}
func TestC017IndependentRiskCertificateAndBaseline(t *testing.T) {
	p := C017Plan{"SYNTHETIC_HOLDOUT", "data", "v1", "caller", "RETURN_COVARIANCE", 10, 11, 12, []string{"a", "b", "c"}, [][]float64{{1, .1, -.2}, {.1, 4, .4}, {-.2, .4, 9}}}
	before := append([]float64(nil), p.Covariance[0]...)
	r, e := C017Compare(p)
	if e != nil || r.Expected != 3 || r.Known != 3 || r.ActualVerified || !reflect.DeepEqual(before, p.Covariance[0]) || r.EqualRisk.MaxRiskDeviation > 1e-9 || r.EqualWeight.MaxRiskDeviation <= .1 {
		t.Fatal(r, e)
	}
	for _, a := range []C017Arm{r.EqualRisk, r.EqualWeight} {
		var variance, sum float64
		rc := make([]float64, 3)
		for i, w := range a.Weights {
			sum += w
			for j, v := range a.Weights {
				rc[i] += w * p.Covariance[i][j] * v
			}
			variance += rc[i]
		}
		if !c017Close(sum, 1) || !c017Close(variance, a.Variance) {
			t.Fatal(a)
		}
		for i, x := range rc {
			if !c017Close(x/variance, a.RiskFractions[i]) {
				t.Fatal(a, rc)
			}
		}
	}
	again, e := C017Compare(p)
	if e != nil || !reflect.DeepEqual(r, again) {
		t.Fatal(again, e)
	}
	r.Assets[0] = "changed"
	if p.Assets[0] != "a" {
		t.Fatal("alias")
	}
	p.AvailableAt = 13
	if _, e = C017Compare(p); e == nil {
		t.Fatal("future estimate accepted")
	}
	p.AvailableAt = 11
	p.Assets[0] = "b"
	if _, e = C017Compare(p); e == nil {
		t.Fatal("duplicate asset accepted")
	}
}
