package historical

import (
	"math"
	"testing"
)

// epsDecompose defines tolerance for floating point comparisons in the variance decomposition tests.
const epsDecompose = 1e-6

func varianceApproxEqual(a, b, tolerance float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	return math.Abs(a-b) <= tolerance
}

func TestH208_DecomposeUnequalGroups(t *testing.T) {
	values := []float64{1, 2, 3, 10, 12, 13}
	groups := []int{0, 0, 0, 1, 1, 1}
	grand, total, within, between, frac, err := DecomposeSS(values, groups)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedGrand := 41.0 / 6.0
	expectedTotal := 881.0 / 6
	expectedWithin := 6.666666666666667
	expectedBetween := 140.16666666666668
	expectedFrac := expectedBetween / expectedTotal
	if !varianceApproxEqual(grand, expectedGrand, epsDecompose) {
		t.Errorf("grand mean: got %v, want %v", grand, expectedGrand)
	}
	if !varianceApproxEqual(total, expectedTotal, epsDecompose) {
		t.Errorf("total SS: got %v, want %v", total, expectedTotal)
	}
	if !varianceApproxEqual(within, expectedWithin, epsDecompose) {
		t.Errorf("within SS: got %v, want %v", within, expectedWithin)
	}
	if !varianceApproxEqual(between, expectedBetween, epsDecompose) {
		t.Errorf("between SS: got %v, want %v", between, expectedBetween)
	}
	if !varianceApproxEqual(frac, expectedFrac, epsDecompose) {
		t.Errorf("frac: got %v, want %v", frac, expectedFrac)
	}
}

func TestH208_DecomposeAllWithin(t *testing.T) {
	values := []float64{1, 2, 3, 1, 2, 3}
	groups := []int{0, 0, 0, 1, 1, 1}
	_, total, within, between, frac, err := DecomposeSS(values, groups)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !varianceApproxEqual(between, 0.0, epsDecompose) {
		t.Errorf("between SS should be zero, got %v", between)
	}
	if !varianceApproxEqual(within, total, epsDecompose) {
		t.Errorf("within should equal total SS, got %v vs %v", within, total)
	}
	if !math.IsNaN(frac) && !varianceApproxEqual(frac, 0.0, epsDecompose) {
		t.Errorf("frac should be 0, got %v", frac)
	}
}

func TestH208_DecomposeAllBetween(t *testing.T) {
	values := []float64{0, 0, 0, 10, 10, 10}
	groups := []int{0, 0, 0, 1, 1, 1}
	_, total, within, between, frac, err := DecomposeSS(values, groups)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !varianceApproxEqual(within, 0.0, epsDecompose) {
		t.Errorf("within SS should be zero, got %v", within)
	}
	if !varianceApproxEqual(between, total, epsDecompose) {
		t.Errorf("between should equal total SS, got %v vs %v", between, total)
	}
	if !varianceApproxEqual(frac, 1.0, epsDecompose) {
		t.Errorf("frac should be 1, got %v", frac)
	}
}

func TestH208_DecomposeSingleton(t *testing.T) {
	values := []float64{5, 10, 15}
	groups := []int{0, 1, 2}
	_, total, within, between, _, err := DecomposeSS(values, groups)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !varianceApproxEqual(within, 0.0, epsDecompose) {
		t.Errorf("within SS should be zero for singletons, got %v", within)
	}
	if !varianceApproxEqual(total, between, epsDecompose) {
		t.Errorf("between should equal total SS, got %v vs %v", between, total)
	}
}

func TestH208_DecomposeConstant(t *testing.T) {
	values := []float64{7, 7, 7}
	groups := []int{0, 1, 2}
	grand, total, within, between, frac, err := DecomposeSS(values, groups)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !varianceApproxEqual(total, 0.0, epsDecompose) {
		t.Errorf("total SS should be zero, got %v", total)
	}
	if !math.IsNaN(frac) {
		t.Errorf("fraction should be NaN for constant outcome, got %v", frac)
	}
	if !varianceApproxEqual(grand, 7.0, epsDecompose) {
		t.Errorf("grand mean should be 7, got %v", grand)
	}
	if !varianceApproxEqual(within, 0.0, epsDecompose) {
		t.Errorf("within should be 0, got %v", within)
	}
	if !varianceApproxEqual(between, 0.0, epsDecompose) {
		t.Errorf("between should be 0, got %v", between)
	}
}

func TestH208_DecomposeLargeOffset(t *testing.T) {
	values := []float64{1, 2, 3, 10, 12, 13}
	groups := []int{0, 0, 0, 1, 1, 1}
	grand1, total1, within1, between1, frac1, err1 := DecomposeSS(values, groups)
	if err1 != nil {
		t.Fatalf("unexpected error: %v", err1)
	}
	offset := 1000.0
	values2 := make([]float64, len(values))
	for i, v := range values {
		values2[i] = v + offset
	}
	grand2, total2, within2, between2, frac2, err2 := DecomposeSS(values2, groups)
	if err2 != nil {
		t.Fatalf("unexpected error: %v", err2)
	}
	if !varianceApproxEqual(grand1, grand2-offset, epsDecompose) {
		t.Errorf("grand mean offset incorrect: %v vs %v", grand1, grand2)
	}
	if !varianceApproxEqual(total1, total2, epsDecompose) {
		t.Errorf("total SS should be invariant to offset, got %v vs %v", total1, total2)
	}
	if !varianceApproxEqual(within1, within2, epsDecompose) {
		t.Errorf("within SS should be invariant to offset, got %v vs %v", within1, within2)
	}
	if !varianceApproxEqual(between1, between2, epsDecompose) {
		t.Errorf("between SS should be invariant to offset, got %v vs %v", between1, between2)
	}
	if !varianceApproxEqual(frac1, frac2, epsDecompose) {
		t.Errorf("fraction between should be invariant to offset, got %v vs %v", frac1, frac2)
	}
}

func TestH208_DecomposeInvalidInput(t *testing.T) {
	values := []float64{1, math.NaN(), 3}
	groups := []int{0, 0, 1}
	_, _, _, _, _, err := DecomposeSS(values, groups)
	if err == nil {
		t.Fatalf("expected error for NaN value, got nil")
	}
	if values[0] != 1 {
		t.Errorf("values should not be mutated")
	}
}

func TestH208_DecomposeInvariantToShuffle(t *testing.T) {
	values := []float64{1, 2, 3, 10, 12, 13}
	groups := []int{0, 0, 0, 1, 1, 1}
	grand1, total1, within1, between1, frac1, err1 := DecomposeSS(values, groups)
	if err1 != nil {
		t.Fatalf("unexpected error: %v", err1)
	}
	// shuffled
	values2 := []float64{13, 10, 1, 12, 2, 3}
	groups2 := []int{1, 1, 0, 1, 0, 0}
	grand2, total2, within2, between2, frac2, err2 := DecomposeSS(values2, groups2)
	if err2 != nil {
		t.Fatalf("unexpected error: %v", err2)
	}
	if !varianceApproxEqual(grand1, grand2, epsDecompose) {
		t.Errorf("grand mean differs after shuffle: %v vs %v", grand1, grand2)
	}
	if !varianceApproxEqual(total1, total2, epsDecompose) {
		t.Errorf("total SS differs after shuffle")
	}
	if !varianceApproxEqual(within1, within2, epsDecompose) {
		t.Errorf("within SS differs after shuffle")
	}
	if !varianceApproxEqual(between1, between2, epsDecompose) {
		t.Errorf("between SS differs after shuffle")
	}
	if !varianceApproxEqual(frac1, frac2, epsDecompose) {
		t.Errorf("fraction differs after shuffle")
	}
}

func TestGroupVarianceContract(t *testing.T) {
	a := []SSRow{{"b", "c", "g", 1e12 + 2}, {"a", "c", "g", 1e12}, {"c", "c", "h", 1e12 + 4}}
	r, e := GroupVariance(a)
	if e != nil || r.Within != 2 || r.Between != 6 || r.Total != 8 || a[0].ID != "b" || r.Groups["g"].Count != 2 {
		t.Fatal(r, e)
	}
	for _, v := range []SSRow{{"a", "c", "g", 0}, {"d", "x", "g", 0}, {"d", "c", "g", math.MaxFloat64}} {
		if _, e := GroupVariance(append(a, v)); e == nil {
			t.Fatal(v)
		}
	}
}
