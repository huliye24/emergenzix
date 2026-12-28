package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func TestC021OriginalCounterexample(t *testing.T) {
	h := []float64{10, 15, 20, 25, 30}
	l := []float64{9, 14, 19, 24, 29}
	x := T900x334ParabolicSAR(h, l, .2, .1, .25)
	if len(x) != 5 || x[1] != 9 || x[2] != 9 {
		t.Error("SAR must be clamped to preceding one/two lows", x)
	}
	x = T900x334ParabolicSAR(h, l, math.NaN(), .1, .25)
	if x != nil {
		t.Error("nonfinite factor must reject", x)
	}
}

func TestC021ClampFactorReversal(t *testing.T) {
	h, l := []float64{10, 15, 20, 25, 30}, []float64{9, 14, 19, 24, 29}
	x, e := c021SAR(h, l, .2, .1, .25, "UP")
	if e != nil || len(x) != 5 || x[1].Factor != .25 || x[2].Factor != .25 || x[2].Extreme != 20 || x[1].SAR != 9 || x[2].SAR != 9 || x[3].SAR != 11.75 {
		t.Fatal(x, e)
	}
	x, e = c021SAR([]float64{10, 11, 12, 30}, []float64{9, 10, 11, 8}, .02, .02, .2, "UP")
	if e != nil || x[3].Direction != "DOWN" || x[3].SAR != 30 || x[3].Factor != .02 || x[3].Reversal != "DOWN" {
		t.Fatal(x, e)
	}
	x, e = c021SAR([]float64{10, 8, 7, 30}, []float64{9, 7, 6, 2}, .02, .02, .2, "DOWN")
	if e != nil || x[3].Direction != "UP" || x[3].SAR != 2 || x[3].Factor != .02 {
		t.Fatal(x, e)
	}
	if T900x334ParabolicSAR([]float64{10}, []float64{11}, .02, .02, .2) != nil {
		t.Fatal("OHLC")
	}
}
func c021Fixture() (C021Plan, []C021Bar) {
	z := C021Identity{c021Scope, "frozen", "v1", "fixture", "BTC", "USD/BTC", "UTC-ms"}
	p := C021Plan{z, 1, 10, 10, 1, 61, 6, 2, .2, .1, .25, "UP"}
	a := []C021Bar{}
	for i, c := range []float64{10, 15, 20, 7, 6, 4} {
		at := 10 + int64(i)*10
		a = append(a, C021Bar{z, at, at + 1, c, c + 1, c - 1, c, true})
	}
	return p, a
}
func TestC021PITAndTurtle(t *testing.T) {
	p, a := c021Fixture()
	before := append([]C021Bar(nil), a...)
	r, e := C021Audit(p, a)
	if e != nil || r.Status != "SYNTHETIC_COMPARISON_ONLY" || r.KnownSAR != 6 || r.KnownTurtle != 4 || r.Common != 4 || r.Reversals != 1 || r.GapReversals != 1 || r.Rows[2].TurtleDirection != "UP" || r.Rows[2].TurtleUpper != 16 || r.Rows[3].SAR.Direction != "DOWN" || r.Empirical != "HOLD" || !reflect.DeepEqual(a, before) {
		t.Fatal(r, e)
	}
	b := append([]C021Bar(nil), a...)
	b[4].High = 100
	q, e := C021Audit(p, b)
	if e != nil || !reflect.DeepEqual(q.Rows[:4], r.Rows[:4]) {
		t.Fatal(q, e)
	}
	q, e = C021Audit(p, append(append([]C021Bar(nil), a[:2]...), a[3:]...))
	if e != nil || q.KnownSAR != 2 || q.Rows[4].SARKnown || q.Missing != 1 || q.Status != "UNKNOWN" {
		t.Fatal(q, e)
	}
	bad := append([]C021Bar(nil), a...)
	bad[2].AvailableAt += 1
	if q, e = C021Audit(p, bad); e == nil || q.Status != "INVALID" {
		t.Fatal(q, e)
	}
}
func TestC021PrefixInvariant(t *testing.T) {
	rng := rand.New(rand.NewSource(21))
	for k := 0; k < 40; k++ {
		h, l := make([]float64, 30), make([]float64, 30)
		for i := range h {
			l[i] = float64(1 + rng.Intn(100))
			h[i] = l[i] + 10
		}
		x, e := c021SAR(h, l, .02, .02, .2, "UP")
		if e != nil {
			t.Fatal(e)
		}
		for i, p := range x {
			y, e := c021SAR(h[:i+1], l[:i+1], .02, .02, .2, "UP")
			if e != nil || p != y[i] || p.Factor < .02 || p.Factor > .2 || (p.Direction == "UP" && p.SAR > l[i]) || (p.Direction == "DOWN" && p.SAR < h[i]) {
				t.Fatal(i, p, y, e)
			}
		}
	}
}

func TestC021NamedC001Comparator(t *testing.T) {
	p, a := c021Fixture()
	q := C021NamedTurtlePlan{p, 1, 1}
	r, e := C021AuditNamedTurtle(q, a)
	if e != nil || r.Status != "SYNTHETIC_C001_ENTRY_COMPARISON_ONLY" || r.Expected != 3 || r.Observed != 3 || r.Common != 3 || r.ExitLifecycle != "NOT_EVALUATED" || r.Execution != "NOT_EVALUATED" || r.Rows[2].C001Known {
		t.Fatal(r, e)
	}
	c := KRAC001KRAClassicC001{EntryLookback: p.TurtlePeriod, ExitLookback: 1, ATRPeriod: 1}
	for i := 3; i < len(a); i++ {
		bars := []domain.Bar{}
		for _, b := range a[i-3 : i+1] {
			bars = append(bars, domain.Bar{Open: b.Open, High: b.High, Low: b.Low, Close: b.Close})
		}
		actual, err := c.Analyze(bars, p.Identity.Instrument)
		x := r.Rows[i]
		if err != nil || !x.C001Known || x.PreviousHigh != actual.PrevHigh || x.PreviousLow != actual.PrevLow || x.N != actual.N || x.Breakout != actual.Breakout || x.Entry != actual.Entry || x.Stop != actual.Stop {
			t.Fatal(i, x, actual, err)
		}
	}
	if r.Rows[3].C001Side != "short" || r.Rows[3].N != 14 || r.Rows[3].Entry != 7 || r.Rows[3].Stop != 35 || !r.Rows[3].StopUsable {
		t.Fatal(r.Rows[3])
	}
	missing := append(append([]C021Bar(nil), a[:1]...), a[2:]...)
	z, e := C021AuditNamedTurtle(q, missing)
	if e != nil || z.Common != 0 || z.Missing != 2 || z.Observed != 1 || z.Status != "UNKNOWN" {
		t.Fatal(z, e)
	}
	mut := append([]C021Bar(nil), a...)
	mut[4].High = 100
	z, e = C021AuditNamedTurtle(q, mut)
	if e != nil || z.Rows[3] != r.Rows[3] {
		t.Fatal(z, e)
	}
	q.ATRPeriod = math.MaxInt
	if z, e = C021AuditNamedTurtle(q, a); e == nil || z.Status != "INVALID" {
		t.Fatal(z, e)
	}
}
