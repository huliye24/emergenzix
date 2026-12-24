package state64

import (
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const dayMs = int64(24 * 60 * 60 * 1000)

func makeBars(n int, intervalMs int64, endMs int64, base, slope float64) []domain.Bar {
	out := make([]domain.Bar, n)
	for i := 0; i < n; i++ {
		close := base + float64(i)*slope
		at := endMs - int64(n-1-i)*intervalMs
		out[i] = domain.Bar{
			Instrument: "BTCUSDT", Interval: "4h",
			OpenTime: at - intervalMs, CloseTime: at,
			Open: close - 0.1, High: close + 1, Low: close - 1, Close: close,
			Volume: 100, QuoteVolume: 100, TakerBuyQuote: 50,
		}
	}
	// Make the final bar a high-volume, buy-pressure, high-range bar.
	last := &out[n-1]
	last.Volume = 1000
	last.QuoteVolume = 1000
	last.TakerBuyQuote = 600
	last.High = last.Close + 10
	last.Low = last.Close - 10
	return out
}

func TestState64AllPositive(t *testing.T) {
	end := int64(1_800_000_000_000)
	h4 := makeBars(300, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	s, err := Compute(h4, d1, end)
	if err != nil {
		t.Fatal(err)
	}
	if s.Label != "111111" || s.State != 63 {
		t.Fatalf("label=%s state=%d bits=%v trend1d=%s trend4h=%s",
			s.Label, s.State, s.Bits, s.Trend1D, s.Trend4H)
	}
	for i, b := range s.Bits {
		if b != 1 {
			t.Fatalf("bit %d (%s) = %d", i, BitNames[i], b)
		}
	}
}

func TestState64InsufficientHistoryFailsClosed(t *testing.T) {
	end := int64(1_800_000_000_000)
	h4 := makeBars(219, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	if _, err := Compute(h4, d1, end); err == nil {
		t.Fatal("219 4h bars must fail closed")
	}
	if _, err := Compute(makeBars(300, 4*60*60*1000, end, 100, 0.5),
		makeBars(219, dayMs, end, 100, 0.5), end); err == nil {
		t.Fatal("219 daily bars must fail closed")
	}
	if _, err := Compute(makeBars(300, 4*60*60*1000, end, 100, 0.5),
		makeBars(300, dayMs, end, 100, 0.5), 0); err == nil {
		t.Fatal("zero asOfMs must fail closed")
	}
}

func TestState64NoFutureBars(t *testing.T) {
	end := int64(1_800_000_000_000)
	h4 := makeBars(300, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	base, err := Compute(h4, d1, end)
	if err != nil {
		t.Fatal(err)
	}
	future := makeBars(1, 4*60*60*1000, end+4*60*60*1000, 10000, 1000)
	h4Future := append(append([]domain.Bar{}, h4...), future...)
	futureDaily := makeBars(1, dayMs, end+dayMs, 10000, 1000)
	d1Future := append(append([]domain.Bar{}, d1...), futureDaily...)
	got, err := Compute(h4Future, d1Future, end)
	if err != nil {
		t.Fatal(err)
	}
	if got.Label != base.Label || got.State != base.State ||
		got.Last4HCloseMs != base.Last4HCloseMs || got.Last1DCloseMs != base.Last1DCloseMs {
		t.Fatalf("future bars changed result: base=%+v got=%+v", base, got)
	}
}

func originalATRSeries(bars []domain.Bar) []float64 {
	out := make([]float64, len(bars))
	var trs []float64
	prev := 0.0
	for i, b := range bars {
		tr := b.High - b.Low
		if i > 0 {
			tr = math.Max(tr, math.Max(math.Abs(b.High-prev), math.Abs(b.Low-prev)))
		}
		trs = append(trs, tr)
		start := len(trs) - 14
		if start < 0 {
			start = 0
		}
		sum := 0.0
		for _, v := range trs[start:] {
			sum += v
		}
		out[i] = sum / float64(len(trs)-start)
		prev = b.Close
	}
	return out
}

func atrBenchBars(n int, random bool) []domain.Bar {
	bars := make([]domain.Bar, n)
	r := rand.New(rand.NewSource(37))
	for i := range bars {
		close := 100 + float64(i)*0.37
		spread := 0.1 + float64(i%7)*0.3
		if i%11 == 0 {
			close += 50
		}
		if random {
			close = 100 + r.Float64()*1000
			spread = r.Float64() * 15
		}
		bars[i] = domain.Bar{Close: close, High: close + spread, Low: close - spread*0.7}
	}
	return bars
}
func TestATRSeriesReference(t *testing.T) {
	for _, n := range []int{0, 1, 13, 14, 15, 220, 10000} {
		for _, random := range []bool{false, true} {
			bars := atrBenchBars(n, random)
			copyBars := append([]domain.Bar{}, bars...)
			got, want := atrSeries(bars), originalATRSeries(bars)
			if len(got) != len(want) || !reflect.DeepEqual(bars, copyBars) {
				t.Fatal("length or mutation")
			}
			for i := range got {
				if math.Float64bits(got[i]) != math.Float64bits(want[i]) {
					t.Fatalf("n=%d random=%v i=%d got=%g want=%g", n, random, i, got[i], want[i])
				}
			}
		}
	}
}

var atrBenchResult []float64

func BenchmarkATRSeries(b *testing.B) {
	for _, n := range []int{220, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			bars := atrBenchBars(n, true)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				atrBenchResult = atrSeries(bars)
			}
		})
	}
}
