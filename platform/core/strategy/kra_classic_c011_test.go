package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"math/rand"
	"reflect"
	"testing"
)

// makeBars produces a slice of Bar with specified close values.
func T900x323makeBars(closes []float64) []domain.Bar {
	bars := make([]domain.Bar, len(closes))
	for i, c := range closes {
		bars[i] = domain.Bar{Close: c}
	}
	return bars
}

func TestT900x323K011TrendUp(t *testing.T) {
	k := T900x323K011{Fast: 3, Slow: 5, Signal: 2}
	closes := []float64{10, 12, 14, 16, 18, 20, 22, 24}
	_, _, trend := k.Positions(T900x323makeBars(closes))
	if !trend {
		t.Fatalf("expected upward trend, got false")
	}
}

func TestT900x323K011TrendDown(t *testing.T) {
	k := T900x323K011{Fast: 3, Slow: 5, Signal: 2}
	closes := []float64{24, 22, 20, 18, 16, 14, 12, 10}
	_, _, trend := k.Positions(T900x323makeBars(closes))
	if trend {
		t.Fatalf("expected downward trend, got true")
	}
}

func TestT900x323K011TrendFlat(t *testing.T) {
	k := T900x323K011{Fast: 3, Slow: 5, Signal: 2}
	// Constant prices produce zero difference.
	closes := []float64{15, 15, 15, 15, 15, 15, 15, 15}
	_, _, trend := k.Positions(T900x323makeBars(closes))
	if trend {
		t.Fatalf("expected flat trend, got true")
	}
}

func TestT900x323K011InsufficientBars(t *testing.T) {
	k := T900x323K011{Fast: 5, Slow: 10, Signal: 4}
	closes := []float64{10, 12, 14} // less than max period 10
	_, _, trend := k.Positions(T900x323makeBars(closes))
	if trend {
		t.Fatalf("expected false trend for insufficient bars, got true")
	}
}

func TestT900x323OriginalHistogramReversal(t *testing.T) {
	k := T900x323K011{Fast: 3, Slow: 5, Signal: 2}
	_, _, trend := k.Positions(T900x323makeBars([]float64{10, 12, 14, 16, 18, 20, 22, 21}))
	if trend {
		t.Fatal("positive MACD but below signal must not confirm upward trend")
	}
}

func t900x323Fixture() (*T900x323K011, T900x323Plan, []T900x323Sample) {
	k := &T900x323K011{3, 5, 2}
	p := T900x323Plan{"BTC", "v1", "synthetic", "10ms", 100, 10, 175, 8}
	a := []T900x323Sample{}
	for i, x := range []float64{10, 12, 14, 16, 18, 20, 22, 21} {
		at := 100 + int64(i)*10
		a = append(a, T900x323Sample{domain.Bar{Instrument: "BTC", Interval: "10ms", OpenTime: at - 10, CloseTime: at, Close: x}, "v1", "synthetic", at + 1, true})
	}
	return k, p, a
}
func TestT900x323FrozenMACD(t *testing.T) {
	k, p, a := t900x323Fixture()
	before := append([]T900x323Sample(nil), a...)
	r, e := T900x323AuditMACD(k, p, a)
	if e != nil || r.Status != "OK" || r.MACD <= 0 || r.Histogram >= 0 || r.Trend != -1 || r.EMABaseline != 1 || r.Observed != 8 || r.DecisionAt != 175 || r.Empirical != "HOLD" || !reflect.DeepEqual(a, before) {
		t.Fatal(r, e)
	}
	short := p
	short.Cutoff = 145
	short.Expected = 5
	r, e = T900x323AuditMACD(k, short, a[:5])
	if e != nil || r.Status != "UNKNOWN" || r.Trend != 0 {
		t.Fatal(r, e)
	}
	missing := append([]T900x323Sample(nil), a[:3]...)
	missing = append(missing, a[4:]...)
	r, e = T900x323AuditMACD(k, p, missing)
	if e != nil || r.Status != "UNKNOWN" || r.Observed != 7 {
		t.Fatal(r, e)
	}
	for _, f := range []func(*T900x323Sample){func(s *T900x323Sample) { s.Available = 176 }, func(s *T900x323Sample) { s.Bar.CloseTime++ }, func(s *T900x323Sample) { s.Bar.Instrument = "ETH" }, func(s *T900x323Sample) { s.Bar.Close = math.NaN() }} {
		bad := append([]T900x323Sample(nil), a...)
		f(&bad[3])
		r, e = T900x323AuditMACD(k, p, bad)
		if e == nil || r.Status != "INVALID" {
			t.Fatal(r, e)
		}
	}
}
func TestT900x323IndependentEMAFormula(t *testing.T) {
	// Independent exponentially weighted closed-form sum, not recursive EMA.
	ema := func(a []float64, p int) float64 {
		alpha := 2 / float64(p+1)
		n := len(a)
		s := a[0] * math.Pow(1-alpha, float64(n-1))
		for i := 1; i < n; i++ {
			s += a[i] * alpha * math.Pow(1-alpha, float64(n-1-i))
		}
		return s
	}
	rng := rand.New(rand.NewSource(323))
	k := &T900x323K011{3, 5, 2}
	for trial := 0; trial < 100; trial++ {
		x := make([]float64, 12)
		for i := range x {
			x[i] = float64(10 + rng.Intn(20))
		}
		ds := []float64{}
		for i := k.Slow - 1; i < len(x); i++ {
			ds = append(ds, ema(x[:i+1], k.Fast)-ema(x[:i+1], k.Slow))
		}
		wantMACD, wantSignal := ds[len(ds)-1], ema(ds, k.Signal)
		r, e := T900x323MACD(k, T900x323makeBars(x))
		if e != nil || r.Status != "OK" || math.Abs(r.MACD-wantMACD) > 1e-12 || math.Abs(r.SignalEMA-wantSignal) > 1e-12 || math.Abs(r.Histogram-(wantMACD-wantSignal)) > 1e-12 {
			t.Fatal(r, e, wantMACD, wantSignal)
		}
		if math.Abs(wantMACD-wantSignal) > 1e-12 && r.Trend != t900x323Direction(wantMACD-wantSignal) {
			t.Fatal("direction", r)
		}
	}
}

func TestT900x323ReviewerPeriodOne(t *testing.T) {
	k := &T900x323K011{1, 2, 1}
	r, e := T900x323MACD(k, T900x323makeBars([]float64{math.Ldexp(1, 54), 1}))
	if e != nil || r.Status != "OK" || r.FastEMA != 1 || r.Histogram != 0 {
		t.Fatal(r, e)
	}
}
func TestT900x323ReviewerMismatchedInterval(t *testing.T) {
	k, p, a := t900x323Fixture()
	p.Interval = "1h"
	for i := range a {
		a[i].Bar.Interval = "1h"
	}
	r, e := T900x323AuditMACD(k, p, a)
	if e == nil || r.Status != "INVALID" {
		t.Fatal(r, e)
	}
}

func TestT900x323IntervalContract(t *testing.T) {
	for _, v := range []struct {
		s    string
		step int64
		ok   bool
	}{{"1h", 3600000, true}, {"10ms", 10, true}, {"4h", 14400000, true}, {"1d", 86400000, true}, {"1h", 10, false}, {"01h", 3600000, false}, {"1M", 2592000000, false}, {"9223372036854775807h", 1, false}} {
		if t900x323IntervalOK(v.s, v.step) != v.ok {
			t.Fatal(v)
		}
	}
}
