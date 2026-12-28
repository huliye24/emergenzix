package strategy

import (
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func TestT900x340OriginalCounterexample(t *testing.T) {
	// High-low=5: close at high produces dimensionless +1, not +5.
	a := []T900x340Candlestick{{10, 5, 10, 100}, {12, 6, 6, 200}}
	got, e := T900x340ChaikinMoneyFlow(a, 2)
	if e != nil || len(got) != 1 || math.Abs(got[0]+1.0/3) > 1e-15 {
		t.Fatal(got, e)
	}
}
func TestT900x340ZeroAndInvalid(t *testing.T) {
	for _, a := range [][]T900x340Candlestick{{{10, 10, 10, 1}}, {{10, 5, 7, 0}}, {{10, 10, 10, 0}}} {
		r, e := T900x340ChaikinMoneyFlow(a, 1)
		if e != nil || len(r) != 1 || !math.IsNaN(r[0]) {
			t.Fatal(r, e)
		}
	}
	r, e := T900x340ChaikinMoneyFlow([]T900x340Candlestick{{10, 10, 10, 0}, {10, 5, 10, math.MaxFloat64}}, 2)
	if e != nil || r[0] != 1 {
		t.Fatal(r, e)
	}
	r, e = T900x340ChaikinMoneyFlow([]T900x340Candlestick{{10, 5, 10, math.MaxFloat64}, {10, 5, 5, math.MaxFloat64}}, 2)
	if e != nil || r[0] != 0 {
		t.Fatal(r, e)
	}
	for _, x := range []T900x340Candlestick{{10, 5, 11, 1}, {10, 5, 5, -1}, {math.Inf(1), 5, 5, 1}, {10, 5, 5, math.NaN()}} {
		if r, e := T900x340ChaikinMoneyFlow([]T900x340Candlestick{x}, 1); e == nil || r != nil {
			t.Fatal(r, e)
		}
	}
	if _, e := T900x340ChaikinMoneyFlow(nil, 0); e == nil {
		t.Fatal("invalid period")
	}
	if r, e := T900x340ChaikinMoneyFlow([]T900x340Candlestick{{10, 5, 6, 1}}, 2); e != nil || len(r) != 0 {
		t.Fatal(r, e)
	}
}
func t900x340Fixture() (T900x340Plan, []T900x340Sample) {
	p := T900x340Plan{"BTC", "v1", "synthetic", "USD/BTC", "BTC", "UTC-ms", 100, 10, 125, 3, 2}
	a := []T900x340Sample{}
	for i := 0; i < 3; i++ {
		at := 100 + int64(i)*10
		a = append(a, T900x340Sample{"BTC", "v1", "synthetic", "USD/BTC", "BTC", at, at + 1, true, T900x340Candlestick{10, 5, 5 + float64(i)*2.5, 100}})
	}
	return p, a
}
func TestT900x340FrozenGrid(t *testing.T) {
	p, a := t900x340Fixture()
	before := append([]T900x340Sample(nil), a...)
	r, e := T900x340AuditCMF(p, a)
	if e != nil || r.Status != "OK" || r.Empirical != "HOLD" || r.Execution != "NOT_EVALUATED" || r.Missing != 0 || r.Observed != 3 || len(r.Windows) != 2 || r.Windows[0].Value != -.5 || r.Windows[0].DecisionAt != 111 || r.Windows[1].Value != .5 || !reflect.DeepEqual(a, before) {
		t.Fatal(r, e)
	}
	r, e = T900x340AuditCMF(p, []T900x340Sample{a[0], a[2]})
	if e != nil || r.Missing != 1 || r.Observed != 2 || r.Status != "UNKNOWN" || r.Windows[0].Missing != 1 || r.Windows[1].Status != "UNKNOWN" {
		t.Fatal(r, e)
	}
	for _, mut := range []func(*T900x340Sample){func(s *T900x340Sample) { s.Available = 126 }, func(s *T900x340Sample) { s.Asset = "ETH" }, func(s *T900x340Sample) { s.PriceUnit = "USDT" }, func(s *T900x340Sample) { s.At = 111 }, func(s *T900x340Sample) { s.Known = false }} {
		bad := append([]T900x340Sample(nil), a...)
		mut(&bad[1])
		r, e = T900x340AuditCMF(p, bad)
		if e == nil || r.Status != "INVALID" || r.Windows != nil {
			t.Fatal(r, e)
		}
	}
}
func TestT900x340IndependentReference(t *testing.T) {
	rng := rand.New(rand.NewSource(340))
	for trial := 0; trial < 100; trial++ {
		a := make([]T900x340Candlestick, 10)
		for i := range a {
			l := float64(1 + rng.Intn(20))
			a[i] = T900x340Candlestick{l + 4, l, l + float64(rng.Intn(5)), float64(1 + rng.Intn(10))}
		}
		before := append([]T900x340Candlestick(nil), a...)
		r, e := T900x340ChaikinMoneyFlow(a, 3)
		if e != nil {
			t.Fatal(e)
		}
		for i, x := range r {
			num, den := 0., 0.
			for _, c := range a[i : i+3] {
				num += (2*c.Close - c.High - c.Low) * c.Volume / (c.High - c.Low)
				den += c.Volume
			}
			if math.Abs(x-num/den) > 1e-14 || math.Abs(x) > 1 {
				t.Fatal(x, num/den)
			}
		}
		if !reflect.DeepEqual(a, before) {
			t.Fatal("mutated input")
		}
	}
}

func TestT900x340ExactUnderflowAndCancellation(t *testing.T) {
	tiny := math.SmallestNonzeroFloat64
	r, e := T900x340ChaikinMoneyFlow([]T900x340Candlestick{{3, 1, 2, 1}, {5, 1, 4, tiny}, {5, 1, 4, tiny}}, 3)
	if e != nil || len(r) != 1 || r[0] != tiny {
		t.Fatal(r, e)
	}
}
func TestT900x340ExactCenterCancellation(t *testing.T) {
	r, e := T900x340ChaikinMoneyFlow([]T900x340Candlestick{{2, math.Ldexp(1, -54), 1, 1}}, 1)
	if e != nil || len(r) != 1 || r[0] != -math.Ldexp(1, -55) {
		t.Fatal(r, e)
	}
}
func TestT900x340WrongVolumeUnit(t *testing.T) {
	p, a := t900x340Fixture()
	p.VolumeUnit = "USD"
	for i := range a {
		a[i].VolumeUnit = "USD"
	}
	r, e := T900x340AuditCMF(p, a)
	if e == nil || r.Status != "INVALID" || r.Windows != nil {
		t.Fatal(r, e)
	}
}

func TestT900x340UTCUnitContract(t *testing.T) {
	p, a := t900x340Fixture()
	r, e := T900x340AuditCMF(p, a)
	if e != nil || r.Status != "OK" || len(r.Windows) != 2 || r.Windows[0].DecisionAt != 111 {
		t.Fatal(r, e)
	}
	for _, unit := range []string{"", "USD", "BANANA", "UTC-s", "UTC-ms "} {
		bad := p
		bad.TimeUnit = unit
		r, e = T900x340AuditCMF(bad, a)
		if e == nil || r.Status != "INVALID" || r.Windows != nil {
			t.Errorf("invalid time unit %q accepted: %+v %v", unit, r, e)
		}
	}
}
