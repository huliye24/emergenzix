package strategy

import (
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func TestT900x336AroonTrend_Up(t *testing.T) {
	prices := []float64{100, 101, 102, 103, 104}
	if got := T900x336AroonTrend(prices, 5); got != "up" {
		t.Fatalf("expected up, got %s", got)
	}
}

func TestT900x336AroonTrend_Down(t *testing.T) {
	prices := []float64{104, 103, 102, 101, 100}
	if got := T900x336AroonTrend(prices, 5); got != "down" {
		t.Fatalf("expected down, got %s", got)
	}
}

func TestT900x336AroonTrend_Sideways(t *testing.T) {
	// same distance for high and low
	prices := []float64{100, 100, 100, 100, 100}
	if got := T900x336AroonTrend(prices, 5); got != "sideways" {
		t.Fatalf("expected sideways, got %s", got)
	}
}

func TestT900x336AroonTrend_WindowBoundary(t *testing.T) {
	// Incomplete window is UNKNOWN, not a shorter retrospective calculation.
	prices := []float64{100, 95, 90, 95, 100}
	if got := T900x336AroonTrend(prices, 10); got != "unknown" {
		t.Fatalf("expected unknown, got %s", got)
	}
}

func TestC023FixedWindowAndAdjacent(t *testing.T) {
	for _, v := range []struct {
		p    []float64
		w    int
		want string
	}{
		{[]float64{1, 3, 1}, 3, "down"},
		{[]float64{1, 2}, 3, "unknown"},
		{[]float64{1, 2}, 0, "unknown"},
	} {
		if got := T900x336AroonTrend(v.p, v.w); got != v.want {
			t.Errorf("%v: got %s want %s", v.p, got, v.want)
		}
	}
}

func c023Fixture(n, w int) (C023Plan, []C023Bar) {
	p := C023Plan{Dataset: "d", Version: "v", Source: "s", Market: "m", PriceUnit: "QUOTE_TICKS", TimeUnit: "UTC_UNIX_MS", Scope: "SYNTHETIC_ENGINEERING", FrozenAt: 89, FirstEnd: 100, Step: 10, Cutoff: 100 + int64(n-1)*10, ExpectedBars: n, Window: w}
	b := make([]C023Bar, n)
	for i := range b {
		end := p.FirstEnd + int64(i)*p.Step
		b[i] = C023Bar{p.Dataset, p.Version, p.Source, p.Market, p.PriceUnit, p.TimeUnit, p.Scope, end, end, true, 10 + int64(i), 9 + int64(i)}
	}
	return p, b
}
func TestC023CausalWindowAndTie(t *testing.T) {
	p, b := c023Fixture(5, 3)
	b[0].High = 20
	b[0].Low = 5
	b[1].High = 20
	b[1].Low = 7
	b[2].High = 15
	b[2].Low = 5
	r, e := C023Audit(p, b)
	q := r.Rows[2]
	if e != nil || r.KnownDecisions != 3 || q.Direction != "DOWN" || q.HighAt != 110 || q.LowAt != 120 || q.UpNumerator != 1 || q.DownNumerator != 2 || q.HighAgeMillis != 10 || q.LowAgeMillis != 0 || q.ScoreDenominator != 2 || r.TradingPermitted {
		t.Fatal(r, e)
	}
	// equal latest high and low recency, not an artificial adjacent exception.
	for i := range b {
		b[i].High = 10
		b[i].Low = 10
	}
	r, e = C023Audit(p, b)
	if e != nil || r.Rows[4].Direction != "SIDEWAYS" || r.Rows[4].UpNumerator != 2 || r.Rows[4].DownNumerator != 2 {
		t.Fatal(r, e)
	}
}
func TestC023MissingLatePrefixAndValidation(t *testing.T) {
	p, b := c023Fixture(6, 3)
	baseline, e := C023Audit(p, b)
	if e != nil {
		t.Fatal(e)
	}
	prefix, e := C023Audit(p, b[:3])
	if e != nil || !reflect.DeepEqual(baseline.Rows[:3], prefix.Rows[:3]) {
		t.Fatal(prefix, e)
	}
	late := append([]C023Bar(nil), b...)
	late[1].AvailableAt = 120
	late[1].High = -1
	late[1].End = b[1].End
	missing := append([]C023Bar(nil), b...)
	missing[1].Known = false
	missing[1].AvailableAt = 0
	missing[1].High = 0
	missing[1].Low = 0
	got, e := C023Audit(p, late)
	want, e2 := C023Audit(p, missing)
	if e != nil || e2 != nil || !reflect.DeepEqual(got, want) || got.KnownDecisions != 2 || got.Rows[2].Known || got.Rows[3].Known || !got.Rows[4].Known {
		t.Fatal(got, want, e, e2)
	}
	for _, mut := range []func(*C023Bar){func(b *C023Bar) { b.Source = "bad" }, func(b *C023Bar) { b.Low = 0 }, func(b *C023Bar) { b.AvailableAt-- }, func(b *C023Bar) { b.End-- }} {
		x := append([]C023Bar(nil), b...)
		mut(&x[2])
		if _, e := C023Audit(p, x); e == nil {
			t.Fatal("invalid visible bar")
		}
	}
	p.Cutoff = 120
	late = append([]C023Bar(nil), b...)
	late[4].High = -1
	late[4].End = -1
	late[4].AvailableAt = p.Cutoff + 1
	got, e = C023Audit(p, late)
	want, e2 = C023Audit(p, b[:3])
	if e != nil || e2 != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, want, e, e2)
	}
	p.FrozenAt = p.FirstEnd - p.Step
	if _, e := C023Audit(p, b); e == nil {
		t.Fatal("posthoc freeze")
	}
	if T900x336AroonTrend([]float64{1, math.NaN()}, 2) != "unknown" || T900x336AroonTrend([]float64{math.Inf(1), 1}, 2) != "unknown" {
		t.Fatal("nonfinite")
	}
}
func TestC023IndependentRecencyReference(t *testing.T) {
	rng := rand.New(rand.NewSource(336))
	for k := 0; k < 128; k++ {
		p, b := c023Fixture(20, 2+rng.Intn(8))
		for i := range b {
			b[i].Low = 1 + int64(rng.Intn(8))
			b[i].High = b[i].Low + int64(rng.Intn(8))
		}
		before := append([]C023Bar(nil), b...)
		r, e := C023Audit(p, b)
		if e != nil {
			t.Fatal(e)
		}
		for i := p.Window - 1; i < len(b); i++ {
			h, l := 0, 0
			hi, lo := b[i].High, b[i].Low
			for j := 1; j < p.Window; j++ {
				x := b[i-j]
				if x.High > hi {
					hi = x.High
					h = j
				}
				if x.Low < lo {
					lo = x.Low
					l = j
				}
			}
			q := r.Rows[i]
			if !q.Known || q.HighAgeMillis != int64(h)*p.Step || q.LowAgeMillis != int64(l)*p.Step || q.UpNumerator != p.Window-1-h || q.DownNumerator != p.Window-1-l {
				t.Fatal(q, h, l)
			}
		}
		if !reflect.DeepEqual(before, b) {
			t.Fatal("mutation")
		}
	}
}

func TestC023RosterAndMissingIdentity(t *testing.T) {
	p, v := c023Fixture(6, 3)
	missing := append([]C023Bar(nil), v...)
	missing[1].Known = false
	missing[1].AvailableAt = 0
	missing[1].High = 0
	missing[1].Low = 0
	want, e := C023Audit(p, missing)
	if e != nil {
		t.Fatal(e)
	}
	sparse := append(append([]C023Bar(nil), v[:1]...), v[2:]...)
	got, e := C023Audit(p, sparse)
	if e != nil || !reflect.DeepEqual(want, got) {
		t.Errorf("sparse shifts roster: %v", e)
	}
	missing[1].Source = "foreign"
	if _, e := C023Audit(p, missing); e == nil {
		t.Error("foreign missing identity")
	}
}

func TestC023NotDueAndSparseRoster(t *testing.T) {
	p, v := c023Fixture(6, 3)
	p.Cutoff = 120
	got, e := C023Audit(p, v)
	if e != nil || got.NotDueBars != 3 || got.UnknownBars != 0 || got.NotDueDecisions != 3 || got.UnknownDecisions != 0 || got.KnownDecisions != 1 {
		t.Fatal(got, e)
	}
	p.Cutoff = 150
	base, e := C023Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	late := v[1]
	late.AvailableAt = 140
	late.Source = "X"
	late.High = -1
	q, e := C023Audit(p, append(v, late))
	if e != nil || !reflect.DeepEqual(q, base) {
		t.Fatal(q, e)
	}
	if _, e := C023Audit(p, append(v, v[1])); e == nil {
		t.Fatal("duplicate timely")
	}
	miss := append([]C023Bar(nil), v...)
	miss[1] = C023Bar{End: v[1].End}
	q, e = C023Audit(p, miss)
	sparse := append(append([]C023Bar(nil), v[:1]...), v[2:]...)
	r, e2 := C023Audit(p, sparse)
	if e != nil || e2 != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, r, e, e2)
	}
}
