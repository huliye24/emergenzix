package historical

import (
	"fmt"
	"reflect"

	"math"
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
	last := &out[n-1]
	last.Volume = 1000
	last.QuoteVolume = 1000
	last.TakerBuyQuote = 600
	last.High = last.Close + 10
	last.Low = last.Close - 10
	return out
}

func TestRunRisingMarketProducesTrades(t *testing.T) {
	end := int64(1_800_000_000_000)
	h4 := makeBars(300, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	r, err := Run("BTCUSDT", h4, d1, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if r.Bars != 300 || r.FinalEquity <= 0 || math.IsNaN(r.FinalEquity) || math.IsInf(r.FinalEquity, 0) {
		t.Fatalf("bad result: %+v", r)
	}
	if r.Trades == 0 {
		t.Fatalf("expected at least one trade in a rising trend: %+v", r)
	}
	if r.Trades != len(r.TradesList) {
		t.Fatalf("trade count mismatch: %d != %d", r.Trades, len(r.TradesList))
	}
}

func TestRunStopLossIsRecorded(t *testing.T) {
	end := int64(1_800_000_000_000)
	h4 := makeBars(300, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	// Crush the last bar through the prior long stop.
	last := &h4[len(h4)-1]
	last.Open = last.Close
	last.Low = 0
	r, err := Run("BTCUSDT", h4, d1, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	stopped := false
	for _, tr := range r.TradesList {
		if tr.Reason == "stop" {
			stopped = true
			break
		}
	}
	if !stopped {
		t.Fatalf("expected a stop trade, got %+v", r.TradesList)
	}
}

func TestRunInsufficientHistoryFailsClosedWithoutTrades(t *testing.T) {
	end := int64(1_800_000_000_000)
	h4 := makeBars(100, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	r, err := Run("BTCUSDT", h4, d1, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	if r.Trades != 0 || r.FinalEquity != DefaultConfig().InitialCapital {
		t.Fatalf("insufficient history must not trade: %+v", r)
	}
}

func TestRunRejectsUnsupportedInstrument(t *testing.T) {
	end := int64(1_800_000_000_000)
	h4 := makeBars(300, 4*60*60*1000, end, 100, 0.5)
	d1 := makeBars(300, dayMs, end, 100, 0.5)
	r, err := Run("AMDUSDT", h4, d1, DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	// Unsupported leverage is rejected by the risk kernel, so no trade opens.
	if r.Trades != 0 {
		t.Fatalf("unsupported instrument must not trade: %+v", r)
	}
}

func fixture131(n, tail int) ([]domain.Bar, []domain.Bar) {
	const end = int64(1800000000000)
	a, b := makeBars(n, dayMs/6, end, 100, .05), makeBars(240+n/6, dayMs, end, 100, .05)
	if tail > 0 {
		b = append(b, makeBars(tail, dayMs, end+int64(tail)*dayMs, 1e8, 10)...)
	}
	return a, b
}
func BenchmarkReplay131(b *testing.B) {
	for _, n := range []int{300, 2000} {
		for _, tail := range []int{0, 2000} {
			a, d := fixture131(n, tail)
			b.Run(fmt.Sprintf("%d/%d", n, tail), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if _, e := Run("BTCUSDT", a, d, DefaultConfig()); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
func TestReplay131Cutoff(t *testing.T) {
	a, d := fixture131(300, 4)
	d[0], d[4] = d[4], d[0]
	d[1] = d[2]
	a[48], a[49] = a[49], a[48]
	a[270].Low = 5
	before := append([]domain.Bar(nil), d...)
	x, e := Run("BTCUSDT", a, d, DefaultConfig())
	y, f := Run("BTCUSDT", a, d[:len(d)-4], DefaultConfig())
	if e != nil || f != nil || !reflect.DeepEqual(x, y) || !reflect.DeepEqual(before, d) {
		t.Fatal(e, f, x, y)
	}
}
