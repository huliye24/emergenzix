package historical

import (
	"math"
	"testing"
)

func T900x153almostEqual(a, b, tol float64) bool {
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff <= tol
}

func TestT900x153LagZeroMatchesVariance(t *testing.T) {
	series := []float64{1, 2, 3, 4, 5}
	mean, lrvar, se, n, L, err := T900x153HACVariance(series, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 5 || L != 0 {
		t.Fatalf("unexpected n/L: %d %d", n, L)
	}
	if !T900x153almostEqual(mean, 3.0, 1e-12) {
		t.Fatalf("mean wrong: %v", mean)
	}
	expectedLRV := 2.0
	if !T900x153almostEqual(lrvar, expectedLRV, 1e-12) {
		t.Fatalf("lrvar wrong: got %v expected %v", lrvar, expectedLRV)
	}
	expectedSE := math.Sqrt(expectedLRV / float64(n))
	if !T900x153almostEqual(se, expectedSE, 1e-12) {
		t.Fatalf("se wrong: got %v expected %v", se, expectedSE)
	}
}

func TestT900x153LagOneAutocov(t *testing.T) {
	series := []float64{1, 2, 2, 4, 5}
	mean1, lrvar1, _, n1, _, err1 := T900x153HACVariance(series, 1)
	if err1 != nil {
		t.Fatalf("unexpected error: %v", err1)
	}
	n := n1
	mean := mean1
	dev := make([]float64, n)
	for i, v := range series {
		dev[i] = v - mean
	}
	var gam0 float64
	for _, d := range dev {
		gam0 += d * d
	}
	gam0 /= float64(n)
	var gamma1 float64
	for t := 1; t < n; t++ {
		gamma1 += dev[t] * dev[t-1]
	}
	gamma1 /= float64(n)
	weight := 1.0 - 1.0/2.0

	expectedLRV := gam0 + 2*weight*gamma1
	if !T900x153almostEqual(lrvar1, expectedLRV, 1e-12) {
		t.Fatalf("lrvar wrong: got %v expected %v", lrvar1, expectedLRV)
	}
}

func TestT900x153ConstantSeries(t *testing.T) {
	series := []float64{7, 7, 7, 7, 7}
	_, lrvar, se, _, _, err := T900x153HACVariance(series, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lrvar != 0 {
		t.Fatalf("expected lrvar 0, got %v", lrvar)
	}
	if se != 0 {
		t.Fatalf("expected se 0, got %v", se)
	}
}

func TestT900x153InvalidLag(t *testing.T) {
	series := []float64{1, 2, 3}
	if _, _, _, _, _, err := T900x153HACVariance(series, -1); err == nil {
		t.Fatalf("expected error for negative lag")
	}
	if _, _, _, _, _, err := T900x153HACVariance(series, 3); err == nil {
		t.Fatalf("expected error for lag >= n")
	}
}

func TestT900x153NaNSeries(t *testing.T) {
	series := []float64{1, math.NaN(), 3}
	if _, _, _, _, _, err := T900x153HACVariance(series, 1); err == nil {
		t.Fatalf("expected error for NaN in series")
	}
}

func TestT900x153NoMutation(t *testing.T) {
	series := []float64{1, 2, 3, 4}
	orig := make([]float64, len(series))
	copy(orig, series)
	_, _, _, _, _, err := T900x153HACVariance(series, 1)
	if err != nil {
		t.Fatalf("unexpected error")
	}
	for i, v := range orig {
		if series[i] != v {
			t.Fatalf("series mutated at %d: original %v got %v", i, v, series[i])
		}
	}
}
