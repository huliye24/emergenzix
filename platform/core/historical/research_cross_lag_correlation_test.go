package historical

import (
	"math"
	"reflect"
	"testing"
)

func TestCorrelationLagsPerfect(t *testing.T) {
	x := []float64{1, 2, 3, 4, 5}
	// y is x shifted by +2, perfectly correlated
	y := []float64{3, 4, 5, 6, 7}
	maxLag := 2
	res, err := CorrelationLags(x, y, maxLag)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 5 {
		t.Fatalf("expected 5 results, got %d", len(res))
	}
	for _, rc := range res {
		if !math.IsNaN(rc.Corr) && rc.Corr != 1 {
			t.Fatalf("lag %d expected corr 1, got %f", rc.Lag, rc.Corr)
		}
	}
}

func TestCorrelationLagsZero(t *testing.T) {
	x := []float64{10, 20, 30, 40}
	y := []float64{10, 20, 30, 40}
	res, err := CorrelationLags(x, y, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 1 || res[0].Lag != 0 || res[0].Corr != 1 {
		t.Fatalf("expected corr 1 at lag0, got %+v", res)
	}
}

func TestCorrelationLagsNegative(t *testing.T) {
	x := []float64{1, 2, 3, 4}
	y := []float64{4, 3, 2, 1}
	res, err := CorrelationLags(x, y, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("expected 1 result, got %d", len(res))
	}
	if res[0].Corr != -1 {
		t.Fatalf("expected corr -1, got %f", res[0].Corr)
	}
}

func TestCorrelationConstantArray(t *testing.T) {
	x := []float64{5, 5, 5, 5}
	y := []float64{1, 2, 3, 4}
	res, err := CorrelationLags(x, y, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 1 {
		t.Fatalf("expected 1 result, got %d", len(res))
	}
	if !math.IsNaN(res[0].Corr) {
		t.Fatalf("expected NaN due to zero variance, got %f", res[0].Corr)
	}
}

func TestCorrelationShortOverlap(t *testing.T) {
	x := []float64{1, 2, 3}
	y := []float64{4, 5, 6}
	res, err := CorrelationLags(x, y, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Result length should be 5 (-2 to 2)
	if len(res) != 5 {
		t.Fatalf("expected 5 results, got %d", len(res))
	}
	// Lag 2 and -2 should produce NaN due to overlap length 1
	if !math.IsNaN(res[0].Corr) || !math.IsNaN(res[4].Corr) {
		t.Fatalf("expected NaN for +/-2 lags, got %+v", res)
	}
}

func TestCorrelationNaNInput(t *testing.T) {
	if _, err := CorrelationLags([]float64{1, math.NaN(), 3}, []float64{4, 5, 6}, 0); err == nil {
		t.Fatal("NaN input was accepted")
	}
	if _, err := CorrelationLags([]float64{1, math.Inf(1), 3}, []float64{4, 5, 6}, 0); err == nil {
		t.Fatal("Inf input was accepted")
	}
}

func TestCorrelationMinOverlapAndWorkBound(t *testing.T) {
	x := []float64{1, 2, 3, 4}
	y := []float64{2, 3, 4, 5}
	res, err := CorrelationLags(x, y, 1, 4)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res {
		if r.Lag != 0 && !math.IsNaN(r.Corr) {
			t.Fatalf("lag %d overlap below min must be undefined, got %v", r.Lag, r.Corr)
		}
	}
	if _, err := CorrelationLags(x, y, 0, 1); err == nil {
		t.Fatal("minOverlap below 2 accepted")
	}
	if _, err := CorrelationLags(make([]float64, 100), make([]float64, 100), 1_000_000); err == nil {
		t.Fatal("excessive lag work accepted")
	}
}

func TestCorrelationLengthMismatch(t *testing.T) {
	x := []float64{1, 2, 3}
	y := []float64{4, 5}
	_, err := CorrelationLags(x, y, 0)
	if err == nil {
		t.Fatalf("expected error on length mismatch, got nil")
	}
}

func TestLag180ExactCenteredAndExtremes(t *testing.T) {
	cases := []struct {
		x, y []float64
		want float64
	}{
		{[]float64{1e9, 1e9 + 1, 1e9 + 2, 1e9 + 3}, []float64{1e9 + 3, 1e9 + 2, 1e9 + 1, 1e9}, -1},
		{[]float64{math.MaxFloat64, -math.MaxFloat64, math.SmallestNonzeroFloat64}, []float64{math.MaxFloat64, -math.MaxFloat64, math.SmallestNonzeroFloat64}, 1},
		{[]float64{math.SmallestNonzeroFloat64, 2 * math.SmallestNonzeroFloat64, 3 * math.SmallestNonzeroFloat64}, []float64{-math.SmallestNonzeroFloat64, -2 * math.SmallestNonzeroFloat64, -3 * math.SmallestNonzeroFloat64}, -1},
		{[]float64{-1, 0, 1}, []float64{1, -2, 1}, 0},
	}
	for _, tc := range cases {
		x0, y0 := append([]float64(nil), tc.x...), append([]float64(nil), tc.y...)
		r, e := CorrelationLags(tc.x, tc.y, 0)
		if e != nil || len(r) != 1 || r[0].N != len(tc.x) || r[0].Corr != tc.want || !reflect.DeepEqual(x0, tc.x) || !reflect.DeepEqual(y0, tc.y) {
			t.Fatal(r, e)
		}
	}
	// Exact nonzero correlation smaller than float64 must not silently report zero.
	x := []float64{math.MaxFloat64, -math.MaxFloat64, math.SmallestNonzeroFloat64, -math.SmallestNonzeroFloat64}
	y := []float64{1, 1, 1, -1}
	if r, e := CorrelationLags(x, y, 0); e == nil || r != nil {
		t.Fatal("nonrepresentable nonzero covariance accepted", r, e)
	}
}
func crossLagSmallReference(x, y []float64, k, minN int) (int, float64) {
	var a, b []float64
	for i := range x {
		j := i + k
		if j >= 0 && j < len(y) {
			a = append(a, x[i])
			b = append(b, y[j])
		}
	}
	n := len(a)
	if n < minN {
		return n, math.NaN()
	}
	sx, sy := 0.0, 0.0
	for i := range a {
		sx += a[i]
		sy += b[i]
	}
	mx, my := sx/float64(n), sy/float64(n)
	xx, yy, xy := 0.0, 0.0, 0.0
	for i := range a {
		dx, dy := a[i]-mx, b[i]-my
		xx += dx * dx
		yy += dy * dy
		xy += dx * dy
	}
	if xx == 0 || yy == 0 {
		return n, math.NaN()
	}
	return n, xy / math.Sqrt(xx*yy)
}
func TestLag180SignAndIndependentReference(t *testing.T) {
	x, y := []float64{2, 7, 1, 9, 3, 5}, []float64{-4, 11, 2, 7, 1, 9}
	r, e := CorrelationLags(x, y, 8, 2)
	if e != nil || len(r) != 17 || r[10].Lag != 2 || r[10].Corr != 1 || r[6].Corr == 1 {
		t.Fatal(r, e)
	}
	for seed := 0; seed < 64; seed++ {
		x, y := make([]float64, 13), make([]float64, 13)
		for i := range x {
			x[i] = float64((i*i+seed*7+i*13)%17 - 8)
			y[i] = float64((i*i*i+seed*11+i*3)%19 - 9)
		}
		a, b := append([]float64(nil), x...), append([]float64(nil), y...)
		r, e := CorrelationLags(x, y, 15, 3)
		if e != nil || len(r) != 31 || !reflect.DeepEqual(x, a) || !reflect.DeepEqual(y, b) {
			t.Fatal(seed, r, e)
		}
		for i, v := range r {
			k := i - 15
			n, w := crossLagSmallReference(x, y, k, 3)
			if v.Lag != k || v.N != n || math.IsNaN(v.Corr) != math.IsNaN(w) || (!math.IsNaN(w) && math.Abs(v.Corr-w) > 1e-12) {
				t.Fatal(seed, k, v, n, w)
			}
		}
	}
}
func TestLag180NativeIntegerBudget(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	for _, k := range []int{-1, maxInt, 500001} {
		if r, e := CorrelationLags([]float64{1}, []float64{1}, k); e == nil || r != nil {
			t.Fatal("invalid lag budget", k, r, e)
		}
	}
	r, e := CorrelationLags([]float64{1, 2, 3}, []float64{1, 2, 3}, 4, 3)
	if e != nil || len(r) != 9 || r[0].N != 0 || r[3].N != 2 || !math.IsNaN(r[3].Corr) || r[4].N != 3 || r[4].Corr != 1 {
		t.Fatal(r, e)
	}
}
