package strategy

import (
	"fmt"
	"math"
	"math/big"
)

const C013MaxRows = 100000

// Each array uses decision index (known by the close of that bar). Tenkan and
// Kijun use 9 and 26 bars. SpanA and SpanB are the cloud plotted at index i
// using the computations from i-26. Chikou is the known close at i, with
// explicit plot coordinate i-26; never index an already-backfilled chart as
// a decision feature. ProjectedA/B are known now for coordinate i+26.
// NaN means unavailable warm-up only, not an accepted missing input.
// Caller supplies a single frozen, chronological, complete slot sequence;
// timestamps/market/source receipts are not proven by this numerical API.
type T900x329IchimokuResult struct {
	Tenkan, Kijun, SpanA, SpanB, Chikou []float64
	ProjectedA, ProjectedB              []float64
	ChikouPlotIndex                     []int
	Regime                              []string
	Expected, CloudDefined              int
}

func T900x329NewIchimoku(high, low, close []float64) (*T900x329IchimokuResult, error) {
	n := len(high)
	if n > C013MaxRows || len(low) != n || len(close) != n {
		return nil, fmt.Errorf("invalid OHLC length or row budget")
	}
	for i := 0; i < n; i++ {
		for _, v := range []float64{high[i], low[i], close[i]} {
			if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, fmt.Errorf("invalid price at %d", i)
			}
		}
		if low[i] > high[i] || close[i] < low[i] || close[i] > high[i] {
			return nil, fmt.Errorf("invalid HLC envelope at %d", i)
		}
	}
	nanSlice := func() []float64 {
		a := make([]float64, n)
		for i := range a {
			a[i] = math.NaN()
		}
		return a
	}
	r := &T900x329IchimokuResult{Tenkan: nanSlice(), Kijun: nanSlice(), SpanA: nanSlice(), SpanB: nanSlice(), Chikou: nanSlice(), ProjectedA: nanSlice(), ProjectedB: nanSlice(), ChikouPlotIndex: make([]int, n), Regime: make([]string, n), Expected: n}
	// Exact positive binary64 midpoint, one round-to-even conversion; avoids
	// overflowing sums and subnormal double rounding.
	midpoint := func(a, b float64) float64 {
		q := new(big.Rat).Add(new(big.Rat).SetFloat64(a), new(big.Rat).SetFloat64(b))
		q.Quo(q, big.NewRat(2, 1))
		v, _ := q.Float64()
		return v
	}
	window := func(i, k int) float64 {
		h, l := high[i], low[i]
		for j := i - k + 1; j < i; j++ {
			if high[j] > h {
				h = high[j]
			}
			if low[j] < l {
				l = low[j]
			}
		}
		return midpoint(l, h)
	}
	for i := 0; i < n; i++ {
		r.ChikouPlotIndex[i] = -1
		r.Regime[i] = "UNKNOWN"
		if i >= 8 {
			r.Tenkan[i] = window(i, 9)
		}
		if i >= 25 {
			r.Kijun[i] = window(i, 26)
			r.ProjectedA[i] = midpoint(r.Tenkan[i], r.Kijun[i])
		}
		if i >= 51 {
			r.ProjectedB[i] = window(i, 52)
		}
		if i >= 26 {
			r.SpanA[i] = r.ProjectedA[i-26]
			r.SpanB[i] = r.ProjectedB[i-26]
			r.Chikou[i] = close[i]
			r.ChikouPlotIndex[i] = i - 26
		}
		if !math.IsNaN(r.SpanA[i]) && !math.IsNaN(r.SpanB[i]) {
			r.CloudDefined++
			// Explicit descriptive regime hypothesis, not a replicated named trading
			// strategy. No price execution, cost, returns or portfolio result.
			hi, lo := math.Max(r.SpanA[i], r.SpanB[i]), math.Min(r.SpanA[i], r.SpanB[i])
			r.Regime[i] = "NEUTRAL"
			if close[i] > hi && r.Tenkan[i] > r.Kijun[i] && close[i] > close[i-26] {
				r.Regime[i] = "UP"
			}
			if close[i] < lo && r.Tenkan[i] < r.Kijun[i] && close[i] < close[i-26] {
				r.Regime[i] = "DOWN"
			}
		}
	}
	return r, nil
}

type T900x329CandlesInfo struct{ High, Low, Close []float64 }

// Single-series convenience. Reject multiple ambiguous series instead of
// ignoring them; reject inconsistent lengths before accessing any elements.
func T900x329FromCandles(cxs []T900x329CandlesInfo) (*T900x329IchimokuResult, error) {
	if len(cxs) == 0 {
		return T900x329NewIchimoku(nil, nil, nil)
	}
	if len(cxs) != 1 {
		return nil, fmt.Errorf("expected exactly one HLC series")
	}
	return T900x329NewIchimoku(cxs[0].High, cxs[0].Low, cxs[0].Close)
}
