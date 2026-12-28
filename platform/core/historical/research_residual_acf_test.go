package historical

import (
	"math"
	"testing"
)

func TestT900x167ResidualACFBasic(t *testing.T) {
	x := []float64{1, 2, 3, 4}
	n, lags, acf, err := T900x167ResidualACF(x, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 4 {
		t.Fatalf("expected n=4 got %d", n)
	}
	expectedLags := []int{0, 1, 2}
	for i, l := range expectedLags {
		if lags[i] != l {
			t.Fatalf("lag %d mismatch: %d", i, lags[i])
		}
	}
	// Compute expected values manually.
	mean := 2.5
	s := []float64{1 - mean, 2 - mean, 3 - mean, 4 - mean}
	var denom float64
	for _, d := range s {
		denom += d * d
	}
	var expect []float64
	for k := 0; k <= 2; k++ {
		var num float64
		for t := k; t < 4; t++ {
			num += s[t] * s[t-k]
		}
		expect = append(expect, num/denom)
	}
	for i, v := range expect {
		if math.Abs(acf[i]-v) > 1e-12 {
			t.Fatalf("acf at lag %d: got %v expected %v", lags[i], acf[i], v)
		}
	}
}

func TestT900x167ResidualACFAlternating(t *testing.T) {
	n := 10
	x := make([]float64, n)
	for i := 0; i < n; i++ {
		x[i] = math.Mod(float64(i), 2)*2 - 1 // 1,-1,1,-1...
	}
	_, lags, acf, err := T900x167ResidualACF(x, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lags[0] != 0 || lags[1] != 1 {
		t.Fatalf("wrong lags: %v", lags)
	}
	// Expected lag1 value
	exp := float64(-(n - 1)) / float64(n)
	if math.Abs(acf[1]-exp) > 1e-12 {
		t.Fatalf("lag1 expected %v got %v", exp, acf[1])
	}
}

func TestT900x167ResidualACFConstant(t *testing.T) {
	x := []float64{5, 5, 5, 5}
	_, _, _, err := T900x167ResidualACF(x, 1)
	if err == nil {
		t.Fatal("expected error for constant series, got nil")
	}
}

func TestT900x167ResidualACFLagBounds(t *testing.T) {
	x := []float64{1, 2, 3}
	_, _, _, err := T900x167ResidualACF(x, 3)
	if err == nil {
		t.Fatal("expected error for maxLag>=n, got nil")
	}
	_, _, _, err = T900x167ResidualACF(x, -1)
	if err == nil {
		t.Fatal("expected error for negative maxLag, got nil")
	}
}

func TestT900x167ResidualACFShiftInvariant(t *testing.T) {
	x := []float64{1, 2, 3, 4, 5}
	_, _, acfOrig, err := T900x167ResidualACF(x, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	shift := []float64{3, 4, 5, 6, 7}
	_, _, acfShift, err := T900x167ResidualACF(shift, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i, v := range acfOrig {
		if math.Abs(v-acfShift[i]) > 1e-12 {
			t.Fatalf("shift invariance failed at lag %d: %v vs %v", i, v, acfShift[i])
		}
	}
}

func TestT900x167ResidualACFNoMutation(t *testing.T) {
	x := []float64{1, 2, 3, 4}
	xCopy := make([]float64, len(x))
	copy(xCopy, x)
	_, _, _, err := T900x167ResidualACF(x, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i, v := range xCopy {
		if x[i] != v {
			t.Fatalf("input mutated at index %d: %v vs %v", i, x[i], v)
		}
	}
}
