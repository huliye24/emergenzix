package historical

import (
	"math"
	"testing"
)

func ohlcApproxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestH192_ParkinsonZeroRange(t *testing.T) {
	bars := []OHLC{{O: 1, H: 1, L: 1, C: 1}}
	mean, n, _, err := Parkinson(bars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 1 {
		t.Fatalf("expected n=1 got %d", n)
	}
	if !ohlcApproxEqual(mean, 0, 1e-12) {
		t.Fatalf("expected mean 0 got %v", mean)
	}
}

func TestH192_ParkinsonHandFormula(t *testing.T) {
	b := OHLC{O: 10, H: 20, L: 5, C: 15}
	mean, n, _, err := Parkinson([]OHLC{b})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 1 {
		t.Fatalf("expected n=1 got %d", n)
	}
	rl := math.Log(b.H / b.L)
	expected := rl * rl / (4 * ln2)
	if !ohlcApproxEqual(mean, expected, 1e-12) {
		t.Fatalf("expected %v got %v", expected, mean)
	}
}

func TestH192_ParkinsonScaleInvariance(t *testing.T) {
	scale := 3.7
	bars := []OHLC{{O: 10, H: 20, L: 5, C: 15}}
	barsScale := []OHLC{{O: 10 * scale, H: 20 * scale, L: 5 * scale, C: 15 * scale}}
	m1, _, _, _ := Parkinson(bars)
	m2, _, _, _ := Parkinson(barsScale)
	if !ohlcApproxEqual(m1, m2, 1e-12) {
		t.Fatalf("scale invariance failed: %v vs %v", m1, m2)
	}
}

func TestH192_ParkinsonInvalidBar(t *testing.T) {
	bars := []OHLC{{O: 10, H: 5, L: 6, C: 10}}
	_, _, _, err := Parkinson(bars)
	if err == nil {
		t.Fatalf("expected error for invalid bar")
	}
}

func TestH192_GKSimplifiedZeroRange(t *testing.T) {
	bars := []OHLC{{O: 2, H: 2, L: 2, C: 2}}
	mean, n, _, err := GKSimplified(bars)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 1 {
		t.Fatalf("expected n=1 got %d", n)
	}
	if !ohlcApproxEqual(mean, 0, 1e-12) {
		t.Fatalf("expected mean 0 got %v", mean)
	}
}

func TestH192_GKSimplifiedHandFormula(t *testing.T) {
	b := OHLC{O: 10, H: 20, L: 5, C: 15}
	mean, n, _, err := GKSimplified([]OHLC{b})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 1 {
		t.Fatalf("expected n=1 got %d", n)
	}
	rl := math.Log(b.H / b.L)
	ro := math.Log(b.C / b.O)
	k := 2*ln2 - 1
	expected := 0.5*rl*rl - k*ro*ro
	if !ohlcApproxEqual(mean, expected, 1e-12) {
		t.Fatalf("expected %v got %v", expected, mean)
	}
}

func TestH192_GKSimplifiedSameRangeDifferentOCH(t *testing.T) {
	b1 := OHLC{O: 10, H: 20, L: 5, C: 15}
	b2 := OHLC{O: 10, H: 20, L: 5, C: 12}
	m1, _, _, err1 := GKSimplified([]OHLC{b1})
	if err1 != nil {
		t.Fatalf("err1: %v", err1)
	}
	m2, _, _, err2 := GKSimplified([]OHLC{b2})
	if err2 != nil {
		t.Fatalf("err2: %v", err2)
	}
	if ohlcApproxEqual(m1, m2, 1e-12) {
		t.Fatalf("expected different contributions for different O/C, got %v and %v", m1, m2)
	}
}

func TestH192_GKSimplifiedScaleInvariance(t *testing.T) {
	scale := 2.1
	bars := []OHLC{{O: 10, H: 30, L: 5, C: 20}}
	barsScale := []OHLC{{O: 10 * scale, H: 30 * scale, L: 5 * scale, C: 20 * scale}}
	m1, _, _, _ := GKSimplified(bars)
	m2, _, _, _ := GKSimplified(barsScale)
	if !ohlcApproxEqual(m1, m2, 1e-12) {
		t.Fatalf("scale invariance failed: %v vs %v", m1, m2)
	}
}

func TestH192_InvalidBarGKSimplified(t *testing.T) {
	bars := []OHLC{{O: 10, H: 5, L: 1, C: 10}}
	_, _, _, err := GKSimplified(bars)
	if err == nil {
		t.Fatalf("expected error for invalid bar")
	}
}

func TestRangeGrid(t *testing.T) {
	b := []OHLC{{1, 1e300, 1e-300, 1}, {2, 2, 2, 2}}
	before := b[0]
	p, g, n, e := OrderedRangeVariance([]int64{1, 2}, b)
	if e != nil || n != 2 || math.IsInf(p+g, 0) || before != b[0] {
		t.Fatal(p, g, n, e)
	}
	if _, _, _, e = OrderedRangeVariance([]int64{2, 2}, b); e == nil {
		t.Fatal("duplicate")
	}
	b[0].H = math.Inf(1)
	if _, _, _, e = OrderedRangeVariance([]int64{1, 2}, b); e == nil {
		t.Fatal("infinity")
	}
}
