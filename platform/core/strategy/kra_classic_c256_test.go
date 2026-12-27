package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func kraC256TestBar(instrument string, open, close float64, ts int64) domain.Bar {
	return domain.Bar{
		Instrument: instrument,
		Interval:   "1h",
		OpenTime:   ts - 1,
		CloseTime:  ts,
		Open:       open,
		High:       math.Max(open, close) + 0.1,
		Low:        math.Min(open, close) - 0.1,
		Close:      close,
		Volume:     100,
	}
}

func kraC256AlignedBars(btcCloses, assetCloses []float64, instrument string) []domain.Bar {
	if len(btcCloses) != len(assetCloses) {
		return nil
	}
	bars := make([]domain.Bar, 0, 2*len(btcCloses))
	for i := range btcCloses {
		btcOpen := btcCloses[i]
		assetOpen := assetCloses[i]
		if i > 0 {
			btcOpen = btcCloses[i-1]
			assetOpen = assetCloses[i-1]
		}
		ts := int64(1000 * (i + 1))
		bars = append(bars,
			kraC256TestBar("BTCUSDT", btcOpen, btcCloses[i], ts),
			kraC256TestBar(instrument, assetOpen, assetCloses[i], ts))
	}
	return bars
}

// kraC256PassingInput returns a BTC 2% pullback, a +1% asset during the
// pullback, and positive asset follow-through that beats BTC.
func kraC256PassingInput() ([]float64, []float64) {
	btc := []float64{100, 99.6, 99.2, 98.8, 98.4, 98, 98, 98}
	asset := []float64{100, 100.2, 100.4, 100.6, 100.8, 101, 101.7, 102.4}
	return btc, asset
}

func TestKRA566KRAClassicC256EvaluateResilientAsset(t *testing.T) {
	btc, asset := kraC256PassingInput()
	bars := kraC256AlignedBars(btc, asset, "ETHUSDT")
	d := (&KRAClassicC256{}).Evaluate(bars, "ETHUSDT")
	if d == nil {
		t.Fatalf("expected a long decision, got nil")
	}
	if d.Kind != domain.DecisionEnter || d.Side != domain.Long || d.RiskUSDT != 0 ||
		d.Instrument != "ETHUSDT" || d.Reason != "C256 WeakMarketResilience" {
		t.Fatalf("unexpected decision: %+v", d)
	}
	if math.IsNaN(d.Confidence) || d.Confidence <= 0 || d.Confidence > 1 {
		t.Fatalf("confidence out of range: %v", d.Confidence)
	}

	// Grouped input(all BTC bars, then all target bars) must behave the same.
	grouped := make([]domain.Bar, 0, len(bars))
	for _, b := range bars {
		if b.Instrument == "BTCUSDT" {
			grouped = append(grouped, b)
		}
	}
	for _, b := range bars {
		if b.Instrument == "ETHUSDT" {
			grouped = append(grouped, b)
		}
	}
	groupedDecision := (&KRAClassicC256{}).Evaluate(grouped, "ETHUSDT")
	if !reflect.DeepEqual(d, groupedDecision) {
		t.Fatalf("interleaved and grouped inputs differ: %+v vs %+v", d, groupedDecision)
	}
}

func TestKRA566KRAClassicC256EvaluateNoSignal(t *testing.T) {
	btc, _ := kraC256PassingInput()
	cases := []struct {
		name  string
		btc   []float64
		asset []float64
	}{
		{
			"flat low-volatility asset",
			btc,
			[]float64{100, 100, 100, 100, 100, 100, 100, 100},
		},
		{
			"tiny low-volatility gain below frozen floor",
			btc,
			[]float64{100, 100.02, 100.04, 100.06, 100.08, 100.1, 100.2, 100.3},
		},
		{
			"asset falls less than BTC but is not positive",
			btc,
			[]float64{100, 99.9, 99.8, 99.7, 99.6, 99.5, 99.8, 100.1},
		},
		{
			"BTC drop below frozen threshold",
			[]float64{100, 100, 100, 100, 100, 99.5, 99.5, 99.5},
			[]float64{100, 100.2, 100.4, 100.6, 100.8, 101, 101.7, 102.4},
		},
		{
			"no post-pullback follow-through",
			btc,
			[]float64{100, 100.2, 100.4, 100.6, 100.8, 101, 100.8, 100.6},
		},
		{
			"follow-through underperforms BTC",
			[]float64{100, 99.6, 99.2, 98.8, 98.4, 98, 98.5, 99},
			[]float64{100, 100.2, 100.4, 100.6, 100.8, 101, 101.05, 101.2},
		},
		{
			"insufficient bars",
			btc[:7],
			[]float64{100, 100.2, 100.4, 100.6, 100.8, 101, 101.7},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := kraC256AlignedBars(tc.btc, tc.asset, "ETHUSDT")
			if d := (&KRAClassicC256{}).Evaluate(bars, "ETHUSDT"); d != nil {
				t.Fatalf("expected nil, got %+v", d)
			}
		})
	}

	// BTC itself is not a relative-resilience candidate.
	btcBars := kraC256AlignedBars(btc, []float64{100, 100.2, 100.4, 100.6, 100.8, 101, 101.7, 102.4}, "BTCUSDT")
	if d := (&KRAClassicC256{}).Evaluate(btcBars, "BTCUSDT"); d != nil {
		t.Fatalf("expected nil when target is BTC, got %+v", d)
	}
}

func TestKRA566KRAClassicC256EvaluateRejectsInvalidInput(t *testing.T) {
	c := &KRAClassicC256{}
	btc, asset := kraC256PassingInput()
	base := kraC256AlignedBars(btc, asset, "ETHUSDT")

	tests := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{"non-finite target close", func(b []domain.Bar) { b[1].Close = math.NaN() }},
		{"infinite benchmark high", func(b []domain.Bar) { b[0].High = math.Inf(1) }},
		{"high below low", func(b []domain.Bar) { b[0].High, b[0].Low = 99, 101 }},
		{"non-positive price", func(b []domain.Bar) { b[1].Open = 0 }},
		{"negative volume", func(b []domain.Bar) { b[1].Volume = -1 }},
		{"misaligned close time", func(b []domain.Bar) { b[6].CloseTime++ }},
		{"benchmark out of order", func(b []domain.Bar) { b[0], b[2] = b[2], b[0] }},
		{"open time not before close", func(b []domain.Bar) { b[0].OpenTime = b[0].CloseTime }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bars := append([]domain.Bar(nil), base...)
			tc.mutate(bars)
			if d := c.Evaluate(bars, "ETHUSDT"); d != nil {
				t.Fatalf("expected nil for invalid input, got %+v", d)
			}
		})
	}

	if d := c.Evaluate(base, ""); d != nil {
		t.Fatalf("expected nil for an empty instrument, got %+v", d)
	}
}

func TestKRA566KRAClassicC256EvaluateDeterministicAndImmutable(t *testing.T) {
	btc, asset := kraC256PassingInput()
	bars := kraC256AlignedBars(btc, asset, "ETHUSDT")
	before := append([]domain.Bar(nil), bars...)
	c := &KRAClassicC256{}
	first := c.Evaluate(bars, "ETHUSDT")
	second := c.Evaluate(bars, "ETHUSDT")
	if first == nil || second == nil {
		t.Fatalf("expected deterministic decisions, got %+v and %+v", first, second)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated evaluations differ: %+v vs %+v", first, second)
	}
	if !reflect.DeepEqual(before, bars) {
		t.Fatalf("Evaluate modified its input")
	}
}
