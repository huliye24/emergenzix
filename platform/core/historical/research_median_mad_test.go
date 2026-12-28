package historical

import (
	"math"
	"testing"
)

func TestT900x166MedianMADOddEvenAndOutlier(t *testing.T) {
	odd, err := T900x166MedianMAD([]float64{1, 2, 100})
	if err != nil || odd.Median != 2 || odd.MAD != 1 || odd.N != 3 || odd.Degenerate {
		t.Fatalf("odd sample wrong: %+v err=%v", odd, err)
	}
	if len(odd.Deviations) != 3 || odd.Deviations[0] != 1 || odd.Deviations[1] != 0 || odd.Deviations[2] != 98 {
		t.Fatalf("outlier deviations not preserved: %+v", odd.Deviations)
	}
	even, err := T900x166MedianMAD([]float64{1, 2, 3, 4})
	if err != nil || even.Median != 2.5 || even.MAD != 1 || even.Degenerate {
		t.Fatalf("even sample wrong: %+v err=%v", even, err)
	}
}

func TestT900x166MedianMADConstantSignedAndImmutable(t *testing.T) {
	constant, err := T900x166MedianMAD([]float64{7, 7, 7})
	if err != nil || !constant.Degenerate || constant.MAD != 0 || constant.ScaledMAD != 0 {
		t.Fatalf("constant sample wrong: %+v err=%v", constant, err)
	}
	signed := []float64{-3, -1, 2, 4}
	before := append([]float64(nil), signed...)
	res, err := T900x166MedianMAD(signed)
	if err != nil || res.Median != 0.5 || res.MAD != 2.5 {
		t.Fatalf("signed sample wrong: %+v err=%v", res, err)
	}
	for i := range signed {
		if signed[i] != before[i] {
			t.Fatal("input mutated")
		}
	}
	large, err := T900x166MedianMAD([]float64{1e308, 1e308})
	if err != nil || large.Median != 1e308 || !large.Degenerate {
		t.Fatalf("large constant wrong: %+v err=%v", large, err)
	}
}

func TestT900x166MedianMADInvalidAndOverflow(t *testing.T) {
	if _, err := T900x166MedianMAD(nil); err == nil {
		t.Fatal("empty sample must reject")
	}
	if _, err := T900x166MedianMAD([]float64{1, math.NaN()}); err == nil {
		t.Fatal("NaN must reject")
	}
	if _, err := T900x166MedianMAD([]float64{1, math.Inf(1)}); err == nil {
		t.Fatal("Inf must reject")
	}
	if _, err := T900x166MedianMAD([]float64{-math.MaxFloat64, math.MaxFloat64}); err == nil {
		t.Fatal("overflowing MAD scaling must reject")
	}
}
