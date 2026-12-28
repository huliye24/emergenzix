package historical

import (
	"math"
	"reflect"
	"testing"
)

func TestT900x172PairedCovarianceBetaLinearAndReversed(t *testing.T) {
	cand := []float64{2, 4, 6, 8}
	ref := []float64{1, 2, 3, 4}
	res, err := T900x172PairedCovarianceBeta(cand, ref)
	if err != nil {
		t.Fatal(err)
	}
	if !res.CorrelationDefined || !res.BetaDefined || math.Abs(res.Correlation-1) > 1e-12 || math.Abs(res.Beta-2) > 1e-12 || math.Abs(res.Intercept) > 1e-12 {
		t.Fatalf("linear stats wrong: %+v", res)
	}
	rev, err := T900x172PairedCovarianceBeta(cand, []float64{4, 3, 2, 1})
	if err != nil || math.Abs(rev.Correlation+1) > 1e-12 || math.Abs(rev.Beta+2) > 1e-12 {
		t.Fatalf("reversed stats wrong: %+v err=%v", rev, err)
	}
}

func TestT900x172PairedCovarianceBetaHandAndOffset(t *testing.T) {
	// candidate [1,2,3], reference [2,4,5]: means 2, 11/3; sample cov = 2, varR = 7/3
	res, err := T900x172PairedCovarianceBeta([]float64{1, 2, 3}, []float64{2, 4, 5})
	if err != nil || math.Abs(res.Covariance-1.5) > 1e-12 || math.Abs(res.VarianceReference-7.0/3.0) > 1e-12 {
		t.Fatalf("hand covariance wrong: %+v err=%v", res, err)
	}
	offset := 1e12
	a := []float64{offset + 1, offset + 2, offset + 3}
	b := []float64{offset + 2, offset + 4, offset + 6}
	o, err := T900x172PairedCovarianceBeta(a, b)
	if err != nil || math.Abs(o.Correlation-1) > 1e-9 || math.Abs(o.Beta-0.5) > 1e-9 {
		t.Fatalf("large offset wrong: %+v err=%v", o, err)
	}
}

func TestT900x172PairedCovarianceBetaConstantsInvalidAndNoMutation(t *testing.T) {
	constant, err := T900x172PairedCovarianceBeta([]float64{1, 2, 3}, []float64{5, 5, 5})
	if err != nil || constant.CorrelationDefined || constant.BetaDefined || constant.Covariance != 0 {
		t.Fatalf("constant reference must be undefined: %+v err=%v", constant, err)
	}
	cand := []float64{1, 2, 3}
	ref := []float64{4, 5, 6}
	beforeC, beforeR := append([]float64(nil), cand...), append([]float64(nil), ref...)
	if _, err := T900x172PairedCovarianceBeta(cand, ref); err != nil {
		t.Fatal(err)
	}
	for i := range cand {
		if cand[i] != beforeC[i] || ref[i] != beforeR[i] {
			t.Fatal("input mutated")
		}
	}
	bad := [][2][]float64{
		{{1}, {1, 2}},
		{{1, math.NaN()}, {1, 2}},
		{{1, math.Inf(1)}, {1, 2}},
		{{1}, {1}},
	}
	for i, c := range bad {
		if _, err := T900x172PairedCovarianceBeta(c[0], c[1]); err == nil {
			t.Fatalf("bad case %d should reject", i)
		}
	}
}

func TestT900x172LargeCommonOffsetAndCorrelationProduct(t *testing.T) {
	a := []float64{1e16, 1e16 + 2}
	r, e := T900x172PairedCovarianceBeta(a, a)
	if e != nil || r.VarianceCandidate != 2 || r.VarianceReference != 2 || r.Covariance != 2 || r.Correlation != 1 || r.Beta != 1 || r.Intercept != 0 {
		t.Fatal("rounded mean distorts centered moments", r, e)
	}
	a = []float64{1e150, 2e150, 3e150}
	r, e = T900x172PairedCovarianceBeta(a, a)
	if e != nil || !r.CorrelationDefined || r.Correlation != 1 || r.Beta != 1 || r.Intercept != 0 {
		t.Fatal("variance product overflow hid finite correlation", r, e)
	}
}

func TestT900x172ExactBoundaries(t *testing.T) {
	a := []float64{1e16, 1e16 + 2}
	x, e := T900x172PairedCovarianceBeta(a, a)
	b := []float64{a[1], a[0]}
	y, e2 := T900x172PairedCovarianceBeta(b, b)
	if e != nil || e2 != nil || !reflect.DeepEqual(x, y) || x.VarianceCandidate != 2 || x.Intercept != 0 {
		t.Fatal(x, y, e, e2)
	}
	r, e := T900x172PairedCovarianceBeta([]float64{7, 7}, []float64{1, 2})
	if e != nil || !r.BetaDefined || r.Beta != 0 || r.Intercept != 7 || r.CorrelationDefined {
		t.Fatal(r, e)
	}
	for _, a := range [][]float64{{1e-200, -1e-200}, {math.MaxFloat64, -math.MaxFloat64}} {
		if r, e = T900x172PairedCovarianceBeta(a, a); e == nil {
			t.Fatal("nonzero underflow or overflow accepted", r)
		}
	}
	if _, e = T900x172PairedCovarianceBeta(make([]float64, T900x172MaxSamples+1), make([]float64, T900x172MaxSamples+1)); e == nil {
		t.Fatal("sample bound")
	}
}
