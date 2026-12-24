package historical

import (
	"math"
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

func TestStationaryBootstrapDeterministic(t *testing.T) {
	x := []float64{1, 2, 8, -2, 4, 6}
	copyX := append([]float64(nil), x...)
	a, err := StationaryBootstrapPairedMean(x, 42, 3, 128)
	if err != nil {
		t.Fatal(err)
	}
	b, err := StationaryBootstrapPairedMean(x, 42, 3, 128)
	if err != nil || !reflect.DeepEqual(a, b) || !reflect.DeepEqual(x, copyX) {
		t.Fatal("nondeterministic or mutated input")
	}
	if len(a.ReplicateMeans) != 128 || a.P025 > a.P975 || math.Abs(a.SampleMean-19.0/6) > 1e-12 {
		t.Fatalf("unexpected means %+v", a)
	}
	sorted := append([]float64(nil), a.ReplicateMeans...)
	sort.Float64s(sorted)
	if a.P025 != sorted[3] || a.P975 != sorted[124] {
		t.Fatal("nearest-rank mismatch")
	}
}

func TestStationaryBootstrapConstantAndFinite(t *testing.T) {
	for _, v := range []float64{0, -7, 5, math.MaxFloat64} {
		r, err := StationaryBootstrapPairedMean([]float64{v, v, v}, 1, 2, 10)
		if err != nil || r.SampleMean != v || r.P025 != v || r.P975 != v {
			t.Fatalf("constant %v: %+v %v", v, r, err)
		}
		for _, x := range r.ReplicateMeans {
			if x != v {
				t.Fatal("constant replicate changed")
			}
		}
	}
}

type stationaryFixedRNG struct {
	f float64
	i int
}

func (r stationaryFixedRNG) Float64() float64 { return r.f }
func (r stationaryFixedRNG) Intn(n int) int   { return r.i % n }

func TestStationaryBootstrapWrapRestart(t *testing.T) {
	if next := stationaryBootstrapNext(2, 3, 0.5, stationaryFixedRNG{f: 0.9, i: 1}); next != 0 {
		t.Fatalf("expected wrap, got %d", next)
	}
	if next := stationaryBootstrapNext(2, 3, 0.5, stationaryFixedRNG{f: 0.1, i: 1}); next != 1 {
		t.Fatalf("expected restart, got %d", next)
	}
	// L=1 restarts every time. Compare exact sampling sequence with a local RNG.
	x := []float64{1, 2, 4}
	r, err := StationaryBootstrapPairedMean(x, 9, 1, 3)
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewSource(9))
	for _, actual := range r.ReplicateMeans {
		sum := x[rng.Intn(3)]
		for j := 1; j < 3; j++ {
			_ = rng.Float64()
			sum += x[rng.Intn(3)]
		}
		if math.Abs(actual-sum/3) > 1e-12 {
			t.Fatalf("restart sequence mismatch: %v != %v", actual, sum/3)
		}
	}
}

func TestStationaryBootstrapInvalidInputs(t *testing.T) {
	cases := []struct {
		name string
		x    []float64
		l    float64
		b    int
	}{
		{"empty", nil, 1, 10}, {"short", []float64{1}, 1, 10}, {"nonfinite", []float64{1, math.NaN()}, 1, 10},
		{"inf", []float64{1, math.Inf(1)}, 1, 10}, {"length zero", []float64{1, 2}, 0, 10}, {"length too long", []float64{1, 2}, 3, 10},
		{"length NaN", []float64{1, 2}, math.NaN(), 10}, {"zero budget", []float64{1, 2}, 1, 0},
		{"excess count", []float64{1, 2}, 1, 10001}, {"excess work", make([]float64, 1001), 1, 10000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, err := StationaryBootstrapPairedMean(tc.x, 0, tc.l, tc.b)
			if err == nil || len(r.ReplicateMeans) != 0 {
				t.Fatal("invalid request accepted")
			}
		})
	}
}

func TestStationaryBootstrapCancellation(t *testing.T) {
	xs := []float64{math.MaxFloat64, -math.MaxFloat64, 1e-20}
	perms := [][]float64{
		{xs[0], xs[1], xs[2]},
		{xs[0], xs[2], xs[1]},
		{xs[2], xs[0], xs[1]},
	}
	for _, perm := range perms {
		report, err := StationaryBootstrapPairedMean(perm, 42, 3, 64)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := float64(1e-20) / 3
		if report.SampleMean != expected {
			t.Fatalf("expected SampleMean %v, got %v", expected, report.SampleMean)
		}
		found := false
		for _, m := range report.ReplicateMeans {
			if math.IsNaN(m) || math.IsInf(m, 0) {
				t.Fatalf("non-finite replicate: %v", m)
			}
			if m == expected {
				found = true

			}
		}
		if !found {
			t.Fatalf("no replicate mean equals expected %v", expected)
		}
	}
}
