package historical

import (
	"math"
	"reflect"
	"testing"
)

func TestH198_CommonRandomVariance(t *testing.T) {
	// Helper to check close with tolerance
	close := func(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

	// 1. Positive covariance scenario
	cand1 := []float64{1, 2, 3}
	base1 := []float64{2, 3, 4}
	res1, err := ComputeCommonRandomVariance(cand1, base1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !close(res1.VarDiff, 0, 1e-9) {
		t.Errorf("expected VarDiff 0, got %v", res1.VarDiff)
	}
	if !close(res1.Cov, 1, 1e-9) {
		t.Errorf("expected Cov 1, got %v", res1.Cov)
	}
	if !close(res1.Difference, -2, 1e-9) {
		t.Errorf("expected Difference -2, got %v", res1.Difference)
	}
	if !close(res1.Ratio, 0, 1e-9) {
		t.Errorf("expected Ratio 0, got %v", res1.Ratio)
	}
	if !close(res1.MeanDiff, -1, 1e-9) {
		t.Errorf("expected MeanDiff -1, got %v", res1.MeanDiff)
	}

	// 2. Exact additive offset
	cand2 := []float64{1, 2, 3}
	base2 := []float64{4, 5, 6}
	res2, err := ComputeCommonRandomVariance(cand2, base2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !close(res2.VarDiff, 0, 1e-9) {
		t.Errorf("expected VarDiff 0, got %v", res2.VarDiff)
	}
	if !close(res2.Cov, 1, 1e-9) {
		t.Errorf("expected Cov 1, got %v", res2.Cov)
	}
	if !close(res2.Difference, -2, 1e-9) {
		t.Errorf("expected Difference -2, got %v", res2.Difference)
	}

	// 3. Negative covariance scenario
	cand3 := []float64{1, 2, 3}
	base3 := []float64{3, 2, 1}
	res3, err := ComputeCommonRandomVariance(cand3, base3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !close(res3.VarDiff, 4, 1e-9) {
		t.Errorf("expected VarDiff 4, got %v", res3.VarDiff)
	}
	if !close(res3.Cov, -1, 1e-9) {
		t.Errorf("expected Cov -1, got %v", res3.Cov)
	}
	if !close(res3.Difference, 2, 1e-9) {
		t.Errorf("expected Difference 2, got %v", res3.Difference)
	}
	if !close(res3.Ratio, 2, 1e-9) {
		t.Errorf("expected Ratio 2, got %v", res3.Ratio)
	}

	// 4. Constant/zero denominator (all values equal)
	cand4 := []float64{5, 5, 5}
	base4 := []float64{5, 5, 5}
	res4, err := ComputeCommonRandomVariance(cand4, base4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !close(res4.VarDiff, 0, 1e-9) {
		t.Errorf("expected VarDiff 0, got %v", res4.VarDiff)
	}
	if !close(res4.Cov, 0, 1e-9) {
		t.Errorf("expected Cov 0, got %v", res4.Cov)
	}
	if math.IsNaN(res4.Ratio) == false {
		t.Errorf("expected NaN ratio for zero reference sum, got %v", res4.Ratio)
	}

	// 5. Large offset numeric guard
	cand5 := []float64{1e9, 1e9 + 1, 1e9 + 2}
	base5 := []float64{1e9 - 1e8, 1e9 - 1e8 + 1, 1e9 - 1e8 + 2}
	res5, err := ComputeCommonRandomVariance(cand5, base5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !close(res5.VarDiff, 0, 1e-6) {
		t.Errorf("large offset variance unexpected: %v", res5.VarDiff)
	}

	// 6. Verify inputs are not mutated
	cand6 := []float64{1, 2, 3}
	base6 := []float64{4, 5, 6}
	copyCand := append([]float64{}, cand6...)
	copyBase := append([]float64{}, base6...)
	_, err = ComputeCommonRandomVariance(cand6, base6)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(cand6, copyCand) || !reflect.DeepEqual(base6, copyBase) {
		t.Errorf("inputs were mutated: %+v vs %+v", cand6, base6)
	}
}

func TestPairedCRN(t *testing.T) {
	ids := []string{"a", "b"}
	a := CRNArm{CRNDesign{"w", "c", "1"}, ids, []float64{1e12, 1e12 + 2}}
	b := a
	b.Values = []float64{2, 0}
	r, e := PairedCRN(ids, a, b)
	if e != nil || r.Ratio != 2 || r.Cov != -2 {
		t.Fatal(r, e)
	}
	b.IDs = []string{"b", "a"}
	if _, e = PairedCRN(ids, a, b); e == nil {
		t.Fatal("alignment")
	}
	if _, e = PairedCRN([]string{"a", "a"}, a, a); e == nil {
		t.Fatal("duplicate")
	}
}

func TestPairedCRNZeroCovariance(t *testing.T) {
	r, e := ComputeCommonRandomVariance([]float64{-1, 0, 1}, []float64{1, -2, 1})
	if e != nil || r.Cov != 0 || r.Ratio != 1 || r.Difference != 0 {
		t.Fatal(r, e)
	}
}
