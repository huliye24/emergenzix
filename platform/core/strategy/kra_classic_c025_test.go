package strategy

import (
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func TestC025OriginalCounterexample(t *testing.T) {
	h := []float64{10, 10, 10, 10}
	l := []float64{5, 5, 5, 5}
	c := []float64{7.5, 7.5, 7.5, 7.5}
	if T900x339IsReversal(h, l, c, 2) {
		t.Error("stationary mid-zone must not be reversal")
	}
	if !math.IsNaN(T900x339WilliamsRSimple([]float64{10, 10, 10}, []float64{10, 10, 10}, []float64{10, 10, 10}, 2)) {
		t.Error("zero range must be UNKNOWN")
	}
}

func TestC025LegacyBounds(t *testing.T) {
	h := []float64{100, 102, 104, 106, 108}
	l := []float64{90, 91, 92, 93, 94}
	c := []float64{99, 101, 103, 105, 107}
	if w := T900x339WilliamsRSimple(h, l, c, 3); math.Abs(w+6.25) > 1e-12 {
		t.Fatal(w)
	}
	if !T900x339IsReversal(append(h, 110), append(l, 95), append(c, 99), 3) {
		t.Fatal("exit high zone")
	}
	for _, p := range []int{-1, 0, math.MaxInt} {
		if !math.IsNaN(T900x339WilliamsRSimple(h, l, c, p)) {
			t.Fatal(p)
		}
	}
	if !math.IsNaN(T900x339WilliamsRSimple(h, l[:3], c, 2)) {
		t.Fatal("different lengths")
	}
	if !math.IsNaN(T900x339WilliamsRSimple(h, l, []float64{99, 101, 103, 105, 109}, 3)) {
		t.Fatal("close outside")
	}
	if !math.IsNaN(T900x339WilliamsRSimple(h, l, []float64{99, 101, 103, 105, math.Inf(1)}, 3)) {
		t.Fatal("nonfinite")
	}
}
func c025Fixture() (C025Plan, []C025Bar) {
	z := C025Identity{c025Scope, "frozen", "v1", "fixture", "BTC", "USD/BTC", "UTC-ms"}
	p := C025Plan{z, 1, 10, 10, 1, 71, 7, 3, 1}
	a := make([]C025Bar, 7)
	for i, c := range []float64{10, 11, 20, 12, 8, 14, 13} {
		at := 10 + int64(i)*10
		a[i] = C025Bar{z, at, at + 1, math.Max(c, 13), math.Min(c, 9), c, true}
	}
	return p, a
}
func TestC025MatchedPIT(t *testing.T) {
	p, a := c025Fixture()
	before := append([]C025Bar(nil), a...)
	r, e := C025Audit(p, a)
	if e != nil || r.Status != "SYNTHETIC_COMPARISON_ONLY" || r.ExpectedComparisons != 3 || r.CommonComparisons != 3 || r.Rows[3].WRReversal != "DOWN" || r.Rows[3].OutcomeEnd != 50 || math.Abs(r.Rows[3].ForwardReturn+1.0/3) > 1e-12 || r.Empirical != "HOLD" || !reflect.DeepEqual(a, before) {
		t.Fatal(r, e)
	}
	for _, q := range []C025Comparison{r.Williams, r.RSI, r.Bollinger} {
		if q.Up+q.Down+q.None != 3 {
			t.Fatal(q)
		}
	}
	b := append([]C025Bar(nil), a...)
	b[4].Close = 9
	q, e := C025Audit(p, b)
	if e != nil || q.Rows[3].WilliamsR != r.Rows[3].WilliamsR || q.Rows[3].WRReversal != r.Rows[3].WRReversal || q.Rows[3].ForwardReturn == r.Rows[3].ForwardReturn {
		t.Fatal(q, e)
	}
	missing := append([]C025Bar(nil), a[:4]...)
	missing = append(missing, a[5:]...)
	q, e = C025Audit(p, missing)
	if e != nil || q.Missing != 1 || q.CommonComparisons >= r.CommonComparisons || q.Rows[3].OutcomeKnown {
		t.Fatal(q, e)
	}
	bad := append([]C025Bar(nil), a...)
	bad[2].AvailableAt = bad[2].End + 2
	if q, e = C025Audit(p, bad); e == nil || q.Status != "INVALID" {
		t.Fatal(q, e)
	}
}
func TestC025IndependentFormula(t *testing.T) {
	rng := rand.New(rand.NewSource(25))
	for k := 0; k < 100; k++ {
		h, l, c := make([]float64, 10), make([]float64, 10), make([]float64, 10)
		hi, lo := 0., 1000.
		for i := range h {
			l[i] = float64(1 + rng.Intn(100))
			h[i] = l[i] + float64(1+rng.Intn(10))
			c[i] = l[i] + float64(rng.Intn(int(h[i]-l[i])+1))
			if i >= 5 {
				hi = math.Max(hi, h[i])
				lo = math.Min(lo, l[i])
			}
		}
		want := -100 * (hi - c[9]) / (hi - lo)
		if got := T900x339WilliamsRSimple(h, l, c, 5); math.Abs(got-want) > 1e-12 {
			t.Fatal(got, want)
		}
	}
}
