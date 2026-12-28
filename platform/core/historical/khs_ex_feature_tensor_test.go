package historical

import (
	"math"
	"testing"
	"time"
)

func TestKHSEx678MaskAliasAndNaN(t *testing.T) {
	ts := []time.Time{time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)}
	mask := []bool{true}
	data := []float64{0}
	a, e := NewFeatureTensor([]string{"a"}, []string{"f"}, ts, data, mask, map[string]string{"f": "USD"}, "h")
	if e != nil {
		t.Fatal(e)
	}
	mask[0] = false
	_, known, e := a.Get(0, 0, 0)
	if e != nil || !known {
		t.Error("mask alias")
	}
	if _, e := NewFeatureTensor([]string{"a"}, []string{"f"}, ts, []float64{math.NaN()}, []bool{true}, map[string]string{"f": "USD"}, "h"); e == nil {
		t.Error("observed NaN accepted")
	}
}

func KHSEx678Fixture() (KHSEx678TensorSpec, []string, []time.Time, []float64, []bool, []time.Time) {
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	ts := []time.Time{start, start.Add(time.Minute), start.Add(2 * time.Minute), start.Add(3 * time.Minute)}
	spec := KHSEx678TensorSpec{UniverseID: "universe", SchemaSHA: KHSEx678Hash("schema"), SourceSHA: KHSEx678Hash("source"), Cutoff: start.Add(4 * time.Minute), Features: []KHSEx678FeatureSpec{{"f0", "USD", time.Minute, 4}, {"f1", "USD", time.Minute, 2}, {"f2", "USD", 2 * time.Minute, 4}}}
	assets := []string{"A", "B"}
	data := make([]float64, 24)
	mask := make([]bool, 24)
	available := make([]time.Time, 24)
	for i := range data {
		data[i] = float64(i)
		f := (i / 4) % 3
		k := i % 4
		mask[i] = f == 0 || f == 1 && k >= 2 || f == 2 && k%2 == 0
		if mask[i] {
			available[i] = ts[k].Add(time.Second)
		}
	}
	return spec, assets, ts, data, mask, available
}
func TestKHSEx678FrozenReference(t *testing.T) {
	s, a, ts, d, m, av := KHSEx678Fixture()
	x, e := KHSEx678NewFrozenTensor(s, a, ts, d, m, av)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		for f := 0; f < 3; f++ {
			for k := 0; k < 4; k++ {
				idx := i*12 + f*4 + k
				v, known, e := x.Get(i, f, k)
				j, e2 := x.FlattenIndex(i, f, k)
				want := d[idx]
				if !m[idx] {
					want = 0
				}
				if e != nil || e2 != nil || j != idx || v != want || known != m[idx] {
					t.Fatal(i, f, k, v, known, j, e, e2)
				}
			}
		}
	}
	y, ok, e := x.Get(0, 0, 0)
	if e != nil || !ok || y != 0 {
		t.Fatal("observed zero")
	}
	v, k, e := x.Get(0, 1, 0)
	if e != nil || k || v != 0 {
		t.Fatal("missing zero")
	}
	ss, times, h, pit := x.KHSEx678FrozenDescriptor()
	if !pit || h == "" || ss.UniverseID != "universe" {
		t.Fatal(ss, h, pit)
	}
	ss.Features[0].Unit = "bad"
	times[0] = time.Time{}
	s.Features[0].Unit = "bad"
	av[0] = time.Time{}
	m[0] = false
	d[0] = 999
	a[0] = "bad"
	ts[0] = time.Time{}
	ss, times, h2, pit := x.KHSEx678FrozenDescriptor()
	y, ok, e = x.Get(0, 0, 0)
	if !pit || h2 != h || ss.Features[0].Unit != "USD" || times[0].IsZero() || e != nil || !ok || y != 0 || x.AssetIDs()[0] != "A" {
		t.Fatal(ss, times, h2, pit)
	}
	slice, flags, e := x.SliceAsset(0)
	if e != nil {
		t.Fatal(e)
	}
	slice[0][0] = 99
	flags[0][0] = false
	y, ok, e = x.Get(0, 0, 0)
	if e != nil || !ok || y != 0 {
		t.Fatal("slice alias")
	}
}
func TestKHSEx678BoundsAndTiming(t *testing.T) {
	for _, f := range []func(*KHSEx678TensorSpec, []string, []time.Time, []float64, []bool, []time.Time){
		func(s *KHSEx678TensorSpec, a []string, ts []time.Time, d []float64, m []bool, av []time.Time) {
			a[1] = a[0]
		},
		func(s *KHSEx678TensorSpec, a []string, ts []time.Time, d []float64, m []bool, av []time.Time) {
			s.Features[1].ID = s.Features[0].ID
		},
		func(s *KHSEx678TensorSpec, a []string, ts []time.Time, d []float64, m []bool, av []time.Time) {
			av[0] = s.Cutoff.Add(time.Second)
		},
		func(s *KHSEx678TensorSpec, a []string, ts []time.Time, d []float64, m []bool, av []time.Time) {
			m[4] = true
			av[4] = ts[0]
		},
		func(s *KHSEx678TensorSpec, a []string, ts []time.Time, d []float64, m []bool, av []time.Time) {
			m[9] = true
			av[9] = ts[1]
		},
		func(s *KHSEx678TensorSpec, a []string, ts []time.Time, d []float64, m []bool, av []time.Time) {
			d[0] = math.Inf(1)
		},
		func(s *KHSEx678TensorSpec, a []string, ts []time.Time, d []float64, m []bool, av []time.Time) {
			ts[1] = ts[0]
		},
	} {
		s, a, ts, d, m, av := KHSEx678Fixture()
		f(&s, a, ts, d, m, av)
		if x, e := KHSEx678NewFrozenTensor(s, a, ts, d, m, av); e == nil || x != nil {
			t.Fatal("invalid accepted")
		}
	}
	if _, e := NewFeatureTensor(make([]string, 1001), []string{"f"}, []time.Time{time.Unix(0, 0).UTC()}, nil, nil, nil, "h"); e == nil {
		t.Fatal("cap")
	}
	s, a, ts, d, m, av := KHSEx678Fixture()
	x, e := KHSEx678NewFrozenTensor(s, a, ts, d, m, av)
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e := x.Get(2, 0, 0); e == nil {
		t.Fatal("bounds")
	}
}
