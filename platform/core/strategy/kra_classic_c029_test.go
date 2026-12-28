package strategy

import (
	"math"
	"math/rand"
	"reflect"
	"testing"
	"time"
)

// helper to build a slice of candles with incremental timestamps.
func T900x344buildCandles(vals [][5]float64) []T900x344Candlestick {
	candles := make([]T900x344Candlestick, len(vals))
	start := time.Unix(0, 0)
	for i, v := range vals {
		candles[i] = T900x344Candlestick{
			Timestamp: start.Add(time.Duration(i) * time.Minute),
			Open:      v[0],
			High:      v[1],
			Low:       v[2],
			Close:     v[3],
			Volume:    v[4],
		}
	}
	return candles
}

func TestT900x344SwingHighLow_basic(t *testing.T) {
	vals := [][5]float64{
		{10, 10, 9, 9, 100}, // 0
		{9, 12, 8, 8, 110},  // 1
		{8, 15, 7, 7, 120},  // 2 - swing high
		{7, 11, 6, 6, 130},  // 3
		{6, 9, 5, 5, 140},   // 4
		{5, 8, 3, 3, 150},   // 5 - swing low
		{4, 7, 4, 4, 160},   // 6
	}
	candles := T900x344buildCandles(vals)
	highs, lows := T900x344SwingHighLow(candles, 1)
	if len(highs) != 1 {
		t.Fatalf("expected 1 swing high, got %d", len(highs))
	}
	if len(lows) != 1 {
		t.Fatalf("expected 1 swing low, got %d", len(lows))
	}
	if highs[0].High != 15 || highs[0].Low != 7 {
		t.Fatalf("unexpected swing high: %+v", highs[0])
	}
	if lows[0].High != 8 || lows[0].Low != 3 {
		t.Fatalf("unexpected swing low: %+v", lows[0])
	}
}

func TestT900x344SwingHighLow_edge_cases(t *testing.T) {
	vals := [][5]float64{
		{10, 10, 9, 9, 100},
		{9, 12, 8, 8, 110},
		{8, 15, 7, 7, 120},
	}
	candles := T900x344buildCandles(vals)
	// With n=1, no bars have enough neighbors (len=3, 2*n=2, but first and last excluded)
	highs, lows := T900x344SwingHighLow(candles, 1)
	if len(highs) != 0 || len(lows) != 0 {
		t.Fatalf("expected no swings for tight slice, got %d highs %d lows", len(highs), len(lows))
	}
	// n less than 1 returns nil slices
	heights, lows2 := T900x344SwingHighLow(candles, 0)
	if heights != nil || lows2 != nil {
		t.Fatalf("expected nil slices for n<1, got %v %v", heights, lows2)
	}
}

func TestT900x344SwingHighLow_with_n2(t *testing.T) {
	vals := [][5]float64{
		{10, 10, 9, 9, 100}, // 0
		{9, 12, 8, 8, 110},  // 1
		{8, 15, 7, 7, 120},  // 2
		{7, 11, 6, 6, 130},  // 3
		{6, 9, 5, 5, 140},   // 4
		{5, 8, 3, 3, 150},   // 5
		{4, 7, 4, 4, 160},   // 6
	}
	candles := T900x344buildCandles(vals)
	highs, lows := T900x344SwingHighLow(candles, 2)
	if len(highs) != 1 || len(lows) != 0 {
		t.Fatalf("expected 1 confirmed high and no unconfirmed tail low, got %d highs %d lows", len(highs), len(lows))
	}
	if highs[0].High != 15 {
		t.Fatalf("high swing mismatch with n=2: %+v", highs[0])
	}
}

func TestC029ReviewUnconfirmedTail(t *testing.T) {
	b := T900x344buildCandles([][5]float64{{10, 10, 9, 9, 100}, {9, 12, 8, 8, 110}, {8, 15, 7, 7, 120}, {7, 11, 6, 6, 130}, {6, 9, 5, 5, 140}, {5, 8, 3, 3, 150}, {4, 7, 4, 4, 160}})
	_, l := T900x344SwingHighLow(b, 2)
	if len(l) != 0 {
		t.Fatalf("pivot without two future confirmations: %v", l)
	}
	b = append(b, T900x344Candlestick{Timestamp: b[len(b)-1].Timestamp.Add(time.Minute), Open: 4, High: 6, Low: 2, Close: 3, Volume: 100})
	_, l = T900x344SwingHighLow(b, 2)
	if len(l) != 0 {
		t.Fatalf("later lower low reclassified pivot: %v", l)
	}
}

func c029Fixture(n int) T900x344C029Config {
	return T900x344C029Config{SourceID: "synthetic-source", DatasetVersion: "synthetic-v1", Market: "fixture-market", PriceUnit: "USD", TimeUnit: "UTC_UNIX_MS", Scope: "SYNTHETIC_ENGINEERING", FrozenAt: 900, FirstClose: 1000, StepMillis: 100, Cutoff: 10000, ExpectedBars: n, Window: 2}
}
func c029Bars(c T900x344C029Config, high, low []float64) []T900x344C029Bar {
	b := make([]T900x344C029Bar, len(high))
	for i := range b {
		at := c.FirstClose + int64(i)*c.StepMillis
		b[i] = T900x344C029Bar{SourceID: c.SourceID, DatasetVersion: c.DatasetVersion, Market: c.Market, PriceUnit: c.PriceUnit, TimeUnit: c.TimeUnit, Scope: c.Scope, CloseAt: at, AvailableAt: at, Known: true, High: high[i], Low: low[i]}
	}
	return b
}

func TestC029CausalConfirmationAndPrefix(t *testing.T) {
	c := c029Fixture(8)
	b := c029Bars(c, []float64{10, 12, 15, 11, 9, 8, 7, 9}, []float64{9, 8, 7, 6, 5, 3, 4, 6})
	b[7].AvailableAt += 10
	before := append([]T900x344C029Bar(nil), b...)
	r, e := T900x344ConfirmSwings(c, b)
	if e != nil || r.Status != "COMPLETE_SYNTHETIC_GEOMETRY" || r.ExpectedCandidates != 4 || r.EvaluatedCandidates != 4 || r.UnknownCandidates != 0 || r.TradingPermitted {
		t.Fatal(r, e)
	}
	for i := 0; i < 4; i++ {
		if r.Rows[i].Resistance.Known {
			t.Fatalf("backdated resistance at %d", i)
		}
	}
	if got := r.Rows[4].Resistance; !got.Known || got.Price != 15 || got.PivotAt != b[2].CloseAt || got.ConfirmedAt != b[4].AvailableAt || !r.Rows[4].NewResistance {
		t.Fatal(got)
	}
	for i := 0; i < 7; i++ {
		if r.Rows[i].Support.Known {
			t.Fatalf("backdated support at %d", i)
		}
	}
	if got := r.Rows[7].Support; !got.Known || got.Price != 3 || got.PivotAt != b[5].CloseAt || got.ConfirmedAt != b[7].AvailableAt || !r.Rows[7].NewSupport {
		t.Fatal(got)
	}
	for n := 0; n <= len(b); n++ {
		prefix, e := T900x344ConfirmSwings(c, b[:n])
		if e != nil || !reflect.DeepEqual(prefix.Rows, r.Rows[:n]) {
			t.Fatalf("prefix %d changed", n)
		}
	}
	if !reflect.DeepEqual(before, b) {
		t.Fatal("input mutated")
	}
}

func TestC029MissingLateTiesAndGrid(t *testing.T) {
	c := c029Fixture(7)
	b := c029Bars(c, []float64{10, 12, 15, 15, 9, 8, 7}, []float64{9, 8, 7, 6, 5, 3, 4})
	// Missing row invalidates neighboring candidate windows; a tied high
	// cannot be a strict swing. Late data remains missing at cutoff.
	b[1].Known = false
	b[1].AvailableAt = 0
	b[1].High = 0
	b[1].Low = 0
	c.Cutoff = b[5].CloseAt
	b[6].High = math.NaN()
	b[6].Low = math.NaN()
	r, e := T900x344ConfirmSwings(c, b)
	if e != nil || r.Status != "UNKNOWN" || r.ExpectedBars != 7 || r.ValidBars != 5 || r.UnknownBars != 2 ||
		r.Rows[1].Status != "MISSING" || r.Rows[6].Status != "AFTER_CUTOFF" || r.Rows[4].Resistance.Known || r.Rows[5].Resistance.Known {
		t.Fatal(r, e)
	}
	if r.ExpectedCandidates != r.EvaluatedCandidates+r.UnknownCandidates {
		t.Fatal("candidate denominator")
	}
	bad := append([]T900x344C029Bar(nil), b...)
	bad[2].CloseAt++
	if _, e := T900x344ConfirmSwings(c, bad); e == nil {
		t.Fatal("off-grid accepted")
	}
	bad = append([]T900x344C029Bar(nil), b...)
	bad[2].AvailableAt = bad[2].CloseAt - 1
	if _, e := T900x344ConfirmSwings(c, bad); e == nil {
		t.Fatal("early availability accepted")
	}
	bad = append([]T900x344C029Bar(nil), b...)
	bad[2].High = math.NaN()
	if _, e := T900x344ConfirmSwings(c, bad); e == nil {
		t.Fatal("known NaN accepted")
	}
	c.Window = 0
	if _, e := T900x344ConfirmSwings(c, b); e == nil {
		t.Fatal("invalid window")
	}
}

func TestC029IndependentStrictWindowReference(t *testing.T) {
	rng := rand.New(rand.NewSource(344))
	for w := 1; w <= 5; w++ {
		for k := 0; k < 30; k++ {
			n := 30
			c := c029Fixture(n)
			c.Window = w
			hi, lo := make([]float64, n), make([]float64, n)
			for i := range hi {
				lo[i] = 1 + float64(rng.Intn(10))
				hi[i] = lo[i] + float64(rng.Intn(10))
			}
			b := c029Bars(c, hi, lo)
			r, e := T900x344ConfirmSwings(c, b)
			if e != nil {
				t.Fatal(e)
			}
			for i, row := range r.Rows {
				wantH, wantL := false, false
				if i >= 2*w {
					p := i - w
					higher, lower := 0, 0
					for j := p - w; j <= p+w; j++ {
						if j != p {
							if hi[p] > hi[j] {
								higher++
							}
							if lo[p] < lo[j] {
								lower++
							}
						}
					}
					wantH, wantL = higher == 2*w, lower == 2*w
				}
				if row.NewResistance != wantH || row.NewSupport != wantL {
					t.Fatalf("oracle w=%d i=%d %+v", w, i, row)
				}
			}
		}
	}
}

func TestC029ReviewRowBinding(t *testing.T) {
	c := c029Fixture(5)
	original := c029Bars(c, []float64{10, 12, 15, 11, 9}, []float64{9, 8, 7, 6, 5})
	for _, mutate := range []func(*T900x344C029Bar){
		func(b *T900x344C029Bar) { b.Market = "other-market" },
		func(b *T900x344C029Bar) { b.SourceID = "unbound-source" },
		func(b *T900x344C029Bar) { b.DatasetVersion = "later-version" },
		func(b *T900x344C029Bar) { b.PriceUnit = "other-currency" },
		func(b *T900x344C029Bar) { b.TimeUnit = "seconds" },
		func(b *T900x344C029Bar) { b.Scope = "REAL_DATA" },
		func(b *T900x344C029Bar) { b.Market = "" },
	} {
		b := append([]T900x344C029Bar(nil), original...)
		mutate(&b[2])
		before := append([]T900x344C029Bar(nil), b...)
		r, e := T900x344ConfirmSwings(c, b)
		if e == nil || r.Status == "COMPLETE_SYNTHETIC_GEOMETRY" || !reflect.DeepEqual(b, before) {
			t.Fatalf("unbound row accepted: %+v %v", r, e)
		}
	}
	// A late payload is not inspected; it cannot create a complete result.
	b := append([]T900x344C029Bar(nil), original...)
	b[4].AvailableAt = c.Cutoff + 1
	b[4].Market = "later-unknown-market"
	r, e := T900x344ConfirmSwings(c, b)
	if e != nil || r.Status == "COMPLETE_SYNTHETIC_GEOMETRY" || r.UnknownBars != 1 {
		t.Fatal(r, e)
	}
}

func TestC029FutureReceiptCannotPoisonVisibleClock(t *testing.T) {
	c := c029Fixture(5)
	c.Cutoff = 1400
	b := c029Bars(c, []float64{10, 12, 15, 11, 9}, []float64{9, 8, 7, 6, 5})
	b[1].AvailableAt = 1401
	b[1].High = math.NaN()
	got, e := T900x344ConfirmSwings(c, b)
	if e != nil || got.ValidBars != 4 || got.UnknownCandidates != 1 || got.Rows[2].DecisionAt != 1200 {
		t.Fatal(got, e)
	}
	b[1].Known = false
	b[1].AvailableAt = 0
	b[1].High = 0
	b[1].Low = 0
	want, e := T900x344ConfirmSwings(c, b)
	if e != nil || !reflect.DeepEqual(want.Rows[2:], got.Rows[2:]) || want.ValidBars != got.ValidBars || want.UnknownCandidates != got.UnknownCandidates {
		t.Fatal(want, got, e)
	}
}

func TestC029UnseenEnvelopeEqualsMissing(t *testing.T) {
	c := c029Fixture(5)
	c.Cutoff = 1400
	b := c029Bars(c, []float64{10, 12, 15, 11, 9}, []float64{9, 8, 7, 6, 5})
	missing := append([]T900x344C029Bar(nil), b...)
	missing[1].Known = false
	missing[1].AvailableAt = 0
	missing[1].High = 0
	missing[1].Low = 0
	want, e := T900x344ConfirmSwings(c, missing)
	if e != nil {
		t.Fatal(e)
	}
	for _, known := range []bool{true, false} {
		late := append([]T900x344C029Bar(nil), b...)
		late[1].AvailableAt = c.Cutoff + 1
		late[1].Known = known
		late[1].High = math.NaN()
		late[1].SourceID = "bad"
		late[1].CloseAt = -1
		got, e := T900x344ConfirmSwings(c, late)
		if e != nil || !reflect.DeepEqual(want, got) {
			t.Fatal("future differs from missing", e)
		}
	}
}

func TestC029ExplicitPriceUnit(t *testing.T) {
	c := c029Fixture(5)
	c.PriceUnit = "arbitrary"
	if _, e := T900x344ConfirmSwings(c, nil); e == nil {
		t.Fatal("unsupported price unit")
	}
}
