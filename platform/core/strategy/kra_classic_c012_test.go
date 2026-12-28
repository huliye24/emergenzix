package strategy

import (
	"math"
	"math/rand"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func T900x325c012Bars(last domain.Bar) []domain.Bar {
	bars := make([]domain.Bar, 4)
	for i := range bars {
		bars[i] = domain.Bar{Instrument: "BTC", Open: 100, High: 101, Low: 99, Close: 100}
	}
	bars = append(bars, last)
	return bars
}

func TestT900x325C012KeltnerSignalsAndBaselines(t *testing.T) {
	up := T900x325c012Bars(domain.Bar{Instrument: "BTC", Open: 115, High: 121, Low: 99, Close: 120})
	res, err := T900x325C012Keltner(up, 3, 3, 0.25)
	if err != nil || res.Status != "OK" || res.Signal != "long" {
		t.Fatalf("Keltner long wrong: %+v err=%v", res, err)
	}
	if res.DonchianUpper != 121 || res.DonchianUpper <= res.Upper {
		t.Fatalf("baseline contrast wrong: %+v", res)
	}
	if res.BollingerUpper <= 0 || res.BollingerLower >= res.BollingerUpper {
		t.Fatalf("Bollinger bands wrong: %+v", res)
	}
	down := T900x325c012Bars(domain.Bar{Instrument: "BTC", Open: 85, High: 101, Low: 79, Close: 80})
	dres, err := T900x325C012Keltner(down, 3, 3, 0.25)
	if err != nil || dres.Signal != "short" {
		t.Fatalf("Keltner short wrong: %+v err=%v", dres, err)
	}
	flat := T900x325c012Bars(domain.Bar{Instrument: "BTC", Open: 100, High: 101, Low: 99, Close: 100})
	fres, err := T900x325C012Keltner(flat, 3, 3, 0.25)
	if err != nil || fres.Signal != "flat" {
		t.Fatalf("Keltner flat wrong: %+v err=%v", fres, err)
	}
	// Calling on a prefix must not depend on later bars.
	prefix, err := T900x325C012Keltner(up[:4], 3, 3, 0.25)
	if err != nil || prefix.Status != "OK" {
		t.Fatalf("prefix evaluation wrong: %+v err=%v", prefix, err)
	}
}

func TestT900x325C012KeltnerInvalidAndImmutable(t *testing.T) {
	bars := T900x325c012Bars(domain.Bar{Instrument: "BTC", Open: 115, High: 121, Low: 99, Close: 120})
	before := append([]domain.Bar(nil), bars...)
	if _, err := T900x325C012Keltner(bars, 3, 3, 0.25); err != nil {
		t.Fatal(err)
	}
	for i := range bars {
		if bars[i] != before[i] {
			t.Fatal("input mutated")
		}
	}
	if _, err := T900x325C012Keltner(bars, 0, 3, 0.25); err == nil {
		t.Fatal("zero EMA period must reject")
	}
	if _, err := T900x325C012Keltner(bars, 3, 3, 0); err == nil {
		t.Fatal("zero multiplier must reject")
	}
	if _, err := T900x325C012Keltner(bars[:2], 3, 3, 0.25); err == nil {
		t.Fatal("insufficient history must reject")
	}
}

func TestT900x325OriginalATRBoundary(t *testing.T) {
	b := []domain.Bar{{Open: 100, High: 101, Low: 99, Close: 100}, {Open: 110, High: 112, Low: 109, Close: 111}}
	r, e := T900x325C012Keltner(b, 1, 1, 1)
	if e != nil || r.ATR != 12 {
		t.Fatalf("ATR period1 must include the latest entire true range: %+v %v", r, e)
	}
}

func TestT900x325FrozenKeltner(t *testing.T) {
	p := T900x325Plan{"BTC", "v1", "synthetic", "10ms", 100, 10, 145, 5}
	base := T900x325c012Bars(domain.Bar{Instrument: "BTC", Open: 110, High: 112, Low: 109, Close: 111})
	a := []T900x325Sample{}
	for i, b := range base {
		at := int64(100 + i*10)
		b.Interval = "10ms"
		b.OpenTime = at - 10
		b.CloseTime = at
		a = append(a, T900x325Sample{b, "v1", "synthetic", at + 1, true})
	}
	before := append([]T900x325Sample(nil), a...)
	r, e := T900x325AuditKeltner(p, a, 3, 3, .5)
	if e != nil || r.Status != "OK" || math.Abs(r.ATR-16.0/3) > 1e-15 || r.Observed != 5 || r.DecisionAt != 145 || r.DonchianBaseline != "long" || r.PriorDonchianUpper != 101 || r.Empirical != "HOLD" || !reflect.DeepEqual(before, a) {
		t.Fatal(r, e)
	}
	missing := append([]T900x325Sample(nil), a[:2]...)
	missing = append(missing, a[3:]...)
	r, e = T900x325AuditKeltner(p, missing, 3, 3, .5)
	if e != nil || r.Status != "UNKNOWN" || r.Observed != 4 {
		t.Fatal(r, e)
	}
	for _, f := range []func(*T900x325Sample){func(s *T900x325Sample) { s.Available = 146 }, func(s *T900x325Sample) { s.Bar.CloseTime++ }, func(s *T900x325Sample) { s.Bar.Instrument = "ETH" }, func(s *T900x325Sample) { s.Bar.Close = math.NaN() }, func(s *T900x325Sample) { s.Bar.Close = 200 }} {
		bad := append([]T900x325Sample(nil), a...)
		f(&bad[2])
		r, e = T900x325AuditKeltner(p, bad, 3, 3, .5)
		if e == nil || r.Status != "INVALID" {
			t.Fatal(r, e)
		}
	}
}
func TestT900x325IndependentATRAndBollinger(t *testing.T) {
	rng := rand.New(rand.NewSource(325))
	for trial := 0; trial < 100; trial++ {
		a := make([]domain.Bar, 12)
		for i := range a {
			x := float64(100 + rng.Intn(20))
			a[i] = domain.Bar{Open: x, High: x + 1, Low: x - 1, Close: x}
		}
		period := 1 + rng.Intn(10)
		r, e := T900x325C012Keltner(a, 3, period, 1.5)
		sum, mean := 0., 0.
		window := a[len(a)-period:]
		for i, b := range window {
			p := a[len(a)-period+i-1].Close
			h := math.Max(b.High, p)
			l := math.Min(b.Low, p)
			sum += h - l
			mean += b.Close
		}
		mean /= float64(period)
		ss := 0.
		for _, b := range window {
			ss += (b.Close - mean) * (b.Close - mean)
		}
		sd := math.Sqrt(ss / float64(period))
		if e != nil || r.Status != "OK" || math.Abs(r.ATR-sum/float64(period)) > 1e-12 || math.Abs(r.BollingerUpper-(mean+2*sd)) > 1e-12 || math.Abs(r.BollingerLower-(mean-2*sd)) > 1e-12 {
			t.Fatal(r, e, sum, mean, sd)
		}
	}
	// Large common offsets do not make variance from x^2-mean^2 vanish.
	// For two closes m,m+4 the population SD=2, upper=m+6.
	m := math.Ldexp(1, 53)
	bars := []domain.Bar{{Open: m, High: m, Low: m, Close: m}, {Open: m, High: m, Low: m, Close: m}, {Open: m + 4, High: m + 4, Low: m + 4, Close: m + 4}}
	r, e := T900x325C012Keltner(bars, 1, 2, 1)
	if e != nil || r.Status != "OK" || r.BollingerUpper != m+6 || r.BollingerLower != m-2 {
		t.Fatal(r, e)
	}
}

func TestT900x325ReviewerPeriodOne(t *testing.T) {
	m := math.Ldexp(1, 54)
	bars := []domain.Bar{{Open: m, High: m, Low: m, Close: m}, {Open: 1, High: 1, Low: 1, Close: 1}}
	r, e := T900x325C012Keltner(bars, 1, 1, 1)
	if e != nil || r.Status != "OK" || r.EMA != 1 {
		t.Fatal(r, e)
	}
}
func TestT900x325ReviewerMismatchedInterval(t *testing.T) {
	p := T900x325Plan{"BTC", "v1", "synthetic", "1h", 100, 10, 115, 2}
	a := []T900x325Sample{}
	for i := 0; i < 2; i++ {
		at := int64(100 + i*10)
		a = append(a, T900x325Sample{domain.Bar{Instrument: "BTC", Interval: "1h", OpenTime: at - 10, CloseTime: at, Open: 100, High: 101, Low: 99, Close: 100}, "v1", "synthetic", at + 1, true})
	}
	r, e := T900x325AuditKeltner(p, a, 1, 1, 1)
	if e == nil || r.Status != "INVALID" {
		t.Fatal(r, e)
	}
}

func TestT900x325IntervalContract(t *testing.T) {
	for _, v := range []struct {
		s    string
		step int64
		ok   bool
	}{{"1h", 3600000, true}, {"10ms", 10, true}, {"4h", 14400000, true}, {"1d", 86400000, true}, {"1h", 10, false}, {"01h", 3600000, false}, {"1M", 2592000000, false}, {"9223372036854775807h", 1, false}} {
		if t900x325IntervalOK(v.s, v.step) != v.ok {
			t.Fatal(v)
		}
	}
}
