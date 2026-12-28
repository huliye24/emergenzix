package strategy

import (
	"math"
	"testing"
)

func TestT900x329IchimokuAccounting(t *testing.T) {
	// Create synthetic series: close = high = low = index+1 for 80 periods.
	n := 80
	high := make([]float64, n)
	low := make([]float64, n)
	close := make([]float64, n)
	for i := 0; i < n; i++ {
		val := float64(i + 1) // start from 1
		high[i] = val
		low[i] = val
		close[i] = val
	}

	res, err := T900x329NewIchimoku(high, low, close)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res.Tenkan) != n || len(res.Kijun) != n || len(res.SpanA) != n || len(res.SpanB) != n || len(res.Chikou) != n {
		t.Fatalf("result slices length mismatch: %v %v %v %v %v", len(res.Tenkan), len(res.Kijun), len(res.SpanA), len(res.SpanB), len(res.Chikou))
	}

	// 1. Tenkan on day 9 (index 8) should equal 5.0
	if got := res.Tenkan[8]; math.IsNaN(got) || math.Abs(got-5.0) > 1e-9 {
		t.Fatalf("Tenkan[8] expected 5.0 got %f", got)
	}

	// 2. Kijun on day 26 (index 25) expected 13.5
	if got := res.Kijun[25]; math.IsNaN(got) || math.Abs(got-13.5) > 1e-9 {
		t.Fatalf("Kijun[25] expected 13.5 got %f", got)
	}

	// 3. SenkouSpanA on index 51 (i=25 + 26) expected 17.75
	if got := res.SpanA[51]; math.IsNaN(got) || math.Abs(got-17.75) > 1e-9 {
		t.Fatalf("SpanA[51] expected 17.75 got %f", got)
	}

	// 4. SenkouSpanB on index 77 (i=51 + 26) expected 26.5
	if got := res.SpanB[77]; math.IsNaN(got) || math.Abs(got-26.5) > 1e-9 {
		t.Fatalf("SpanB[77] expected 26.5 got %f", got)
	}

	// 5. At decision index 26 the current close plots to coordinate 0.
	if got := res.Chikou[26]; math.IsNaN(got) || math.Abs(got-27.0) > 1e-9 || res.ChikouPlotIndex[26] != 0 {
		t.Fatalf("Chikou[26] expected 27.0 got %f", got)
	}

	// 6. Verify early values are NaN
	if !math.IsNaN(res.Tenkan[0]) {
		t.Fatalf("Tenkan[0] expected NaN got %f", res.Tenkan[0])
	}
	if !math.IsNaN(res.Kijun[0]) {
		t.Fatalf("Kijun[0] expected NaN got %f", res.Kijun[0])
	}
	if !math.IsNaN(res.SpanA[0]) {
		t.Fatalf("SpanA[0] expected NaN got %f", res.SpanA[0])
	}
	if !math.IsNaN(res.SpanB[0]) {
		t.Fatalf("SpanB[0] expected NaN got %f", res.SpanB[0])
	}
	if !math.IsNaN(res.Chikou[0]) {
		t.Fatalf("Chikou[0] expected NaN got %f", res.Chikou[0])
	}
}

func TestC013RegressionDecisionChikouAndMalformed(t *testing.T) {
	t.Run("decision close rather than old close", func(t *testing.T) {
		h, l, c := make([]float64, 27), make([]float64, 27), make([]float64, 27)
		for i := range h {
			h[i] = float64(i + 1)
			l[i] = h[i]
			c[i] = h[i]
		}
		r, e := T900x329NewIchimoku(h, l, c)
		if e != nil || r.Chikou[26] != 27 {
			t.Fatalf("Chikou at decision 26 must be latest known close 27, got %+v %v", r, e)
		}
	})
	t.Run("malformed candle series errors instead of panic", func(t *testing.T) {
		defer func() {
			if p := recover(); p != nil {
				t.Errorf("malformed candles panicked: %v", p)
			}
		}()
		if _, e := T900x329FromCandles([]T900x329CandlesInfo{{High: []float64{1}, Low: nil, Close: []float64{1}}}); e == nil {
			t.Error("malformed series accepted")
		}
	})
}

func TestC013PrefixAndRegimes(t *testing.T) {
	for _, slope := range []int{-1, 0, 1} {
		n := 100
		h, l, c := make([]float64, n), make([]float64, n), make([]float64, n)
		for i := range c {
			c[i] = float64(200 + slope*i)
			h[i] = c[i] + 1
			l[i] = c[i] - 1
		}
		full, e := T900x329NewIchimoku(h, l, c)
		if e != nil {
			t.Fatal(e)
		}
		want := map[int]string{-1: "DOWN", 0: "NEUTRAL", 1: "UP"}[slope]
		if full.CloudDefined != 23 || full.Regime[76] != "UNKNOWN" || full.Regime[99] != want {
			t.Fatalf("bad cloud/regime %v %d", full.Regime[99], full.CloudDefined)
		}
		eq := func(a, b float64) bool { return a == b || math.IsNaN(a) && math.IsNaN(b) }
		for end := 1; end <= n; end++ {
			p, e := T900x329NewIchimoku(h[:end], l[:end], c[:end])
			if e != nil {
				t.Fatal(e)
			}
			i := end - 1
			for _, pair := range [][2]float64{{p.Tenkan[i], full.Tenkan[i]}, {p.Kijun[i], full.Kijun[i]}, {p.SpanA[i], full.SpanA[i]}, {p.SpanB[i], full.SpanB[i]}, {p.Chikou[i], full.Chikou[i]}, {p.ProjectedA[i], full.ProjectedA[i]}, {p.ProjectedB[i], full.ProjectedB[i]}} {
				if !eq(pair[0], pair[1]) {
					t.Fatalf("future changed past %d", i)
				}
			}
			if p.ChikouPlotIndex[i] != full.ChikouPlotIndex[i] || p.Regime[i] != full.Regime[i] {
				t.Fatal("future changed attribution")
			}
			if i >= 26 && (p.Chikou[i] != c[i] || p.ChikouPlotIndex[i] != i-26) {
				t.Fatal("invalid lagging plot")
			}
			if i >= 51 {
				// Independent linear-window reference; average of the endpoints.
				wantB := (c[i] + c[i-51]) / 2
				if p.ProjectedB[i] != wantB {
					t.Fatalf("reference span B %v != %v", p.ProjectedB[i], wantB)
				}
			}
		}
	}
}
func TestC013RejectAndExtreme(t *testing.T) {
	for _, v := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, e := T900x329NewIchimoku([]float64{v}, []float64{1}, []float64{1}); e == nil {
			t.Fatal("invalid value accepted")
		}
	}
	if _, e := T900x329NewIchimoku([]float64{1}, []float64{2}, []float64{1}); e == nil {
		t.Fatal("inverted envelope accepted")
	}
	if _, e := T900x329NewIchimoku(make([]float64, C013MaxRows+1), make([]float64, C013MaxRows+1), make([]float64, C013MaxRows+1)); e == nil {
		t.Fatal("budget accepted")
	}
	a := make([]float64, 80)
	for i := range a {
		a[i] = math.MaxFloat64
	}
	r, e := T900x329NewIchimoku(a, a, a)
	if e != nil || r.Tenkan[79] != math.MaxFloat64 || r.SpanA[79] != math.MaxFloat64 || r.SpanB[79] != math.MaxFloat64 {
		t.Fatalf("overflow %v %v", r, e)
	}
	if _, e := T900x329FromCandles([]T900x329CandlesInfo{{}, {}}); e == nil {
		t.Fatal("ambiguous series accepted")
	}
}

func TestC013SubnormalMidpointRoundToEven(t *testing.T) {
	d := math.SmallestNonzeroFloat64
	h, l, c := make([]float64, 9), make([]float64, 9), make([]float64, 9)
	for i := range h {
		h[i] = 2 * d
		l[i] = d
		c[i] = d
	}
	r, e := T900x329NewIchimoku(h, l, c)
	if e != nil || r.Tenkan[8] != 2*d {
		t.Fatalf("exact midpoint 1.5 delta must round to 2 delta, got %g err %v", r.Tenkan[8], e)
	}
}
