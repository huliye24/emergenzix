package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func KRAC160kraC160TestBar(instrument string, index int64, open, high, low, close, volume float64) domain.Bar {
	return domain.Bar{
		Instrument: instrument,
		Interval:   "1m",
		OpenTime:   index * 60000,
		CloseTime:  index*60000 + 59999,
		Open:       open,
		High:       high,
		Low:        low,
		Close:      close,
		Volume:     volume,
	}
}

func KRAC160kraC160TestSeries(instrument string, base int64, open, close float64, count int) []domain.Bar {
	bars := make([]domain.Bar, 0, count)
	step := (close - open) / float64(count)
	prev := open
	for i := 0; i < count; i++ {
		o := prev
		c := open + step*float64(i+1)
		hi := math.Max(o, c) + 0.01
		lo := math.Min(o, c) - 0.01
		bars = append(bars, KRAC160kraC160TestBar(instrument, base+int64(i), o, hi, lo, c, 100))
		prev = c
	}
	return bars
}

func KRAC160kraC160TestSystematicBars() []domain.Bar {
	bars := KRAC160kraC160TestSeries("BTCUSDT", 0, 100, 97, 3)
	bars = append(bars, KRAC160kraC160TestSeries("ETHUSDT", 0, 100, 98, 3)...)
	bars = append(bars, KRAC160kraC160TestSeries("SOLUSDT", 0, 100, 98, 3)...)
	return bars
}

func TestKRAC160KRAClassicC160SystematicShock(t *testing.T) {
	var k KRAC160KRAClassicC160
	got := k.Evaluate(KRAC160kraC160TestSystematicBars(), "BTCUSDT")
	if got == nil {
		t.Fatal("expected a systematic shock decision, got nil")
	}
	if got.Kind != domain.DecisionEnter || got.Side != domain.Short {
		t.Fatalf("unexpected kind/side: %v/%v", got.Kind, got.Side)
	}
	if got.Instrument != "BTCUSDT" {
		t.Fatalf("unexpected instrument: %q", got.Instrument)
	}
	if got.RiskUSDT != 0 {
		t.Fatalf("RiskUSDT must be 0, got %v", got.RiskUSDT)
	}
	if got.Confidence != 1.0 {
		t.Fatalf("expected confidence 1.0, got %v", got.Confidence)
	}
	if got.Reason != "C160 SystematicShock" {
		t.Fatalf("unexpected reason: %q", got.Reason)
	}
}

func TestKRAC160KRAClassicC160MajorityBreadth(t *testing.T) {
	bars := KRAC160kraC160TestSeries("BTCUSDT", 0, 100, 97, 3)
	bars = append(bars, KRAC160kraC160TestSeries("ETHUSDT", 0, 100, 98, 3)...)
	bars = append(bars, KRAC160kraC160TestSeries("SOLUSDT", 0, 100, 98, 3)...)
	bars = append(bars, KRAC160kraC160TestSeries("XRPUSDT", 0, 100, 101, 3)...)
	var k KRAC160KRAClassicC160
	got := k.Evaluate(bars, "BTCUSDT")
	if got == nil {
		t.Fatal("expected decision with 2 of 3 peers declining, got nil")
	}
	want := 2.0 / 3.0
	if math.Abs(got.Confidence-want) > 1e-9 {
		t.Fatalf("expected confidence %v, got %v", want, got.Confidence)
	}
}

func TestKRAC160KRAClassicC160SingleAssetAnomalyRejected(t *testing.T) {
	bars := KRAC160kraC160TestSeries("BTCUSDT", 0, 100, 97, 3)
	bars = append(bars, KRAC160kraC160TestSeries("ETHUSDT", 0, 100, 100.5, 3)...)
	bars = append(bars, KRAC160kraC160TestSeries("SOLUSDT", 0, 100, 100.5, 3)...)
	var k KRAC160KRAClassicC160
	if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
		t.Fatalf("single-asset anomaly must be rejected, got %+v", got)
	}
}

func TestKRAC160KRAClassicC160TargetNotDeclining(t *testing.T) {
	bars := KRAC160kraC160TestSeries("BTCUSDT", 0, 100, 101, 3)
	bars = append(bars, KRAC160kraC160TestSeries("ETHUSDT", 0, 100, 98, 3)...)
	bars = append(bars, KRAC160kraC160TestSeries("SOLUSDT", 0, 100, 98, 3)...)
	var k KRAC160KRAClassicC160
	if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
		t.Fatalf("rising target must not produce a shock decision, got %+v", got)
	}
}

func TestKRAC160KRAClassicC160InsufficientPeerContext(t *testing.T) {
	var k KRAC160KRAClassicC160
	onlyTarget := KRAC160kraC160TestSeries("BTCUSDT", 0, 100, 97, 3)
	if got := k.Evaluate(onlyTarget, "BTCUSDT"); got != nil {
		t.Fatalf("missing peers must return nil, got %+v", got)
	}
	onePeer := append(onlyTarget, KRAC160kraC160TestSeries("ETHUSDT", 0, 100, 98, 3)...)
	if got := k.Evaluate(onePeer, "BTCUSDT"); got != nil {
		t.Fatalf("one peer is not enough market context, got %+v", got)
	}
}

func TestKRAC160KRAClassicC160InsufficientBars(t *testing.T) {
	bars := KRAC160kraC160TestSeries("BTCUSDT", 0, 100, 99, 2)
	bars = append(bars, KRAC160kraC160TestSeries("ETHUSDT", 0, 100, 98, 3)...)
	bars = append(bars, KRAC160kraC160TestSeries("SOLUSDT", 0, 100, 98, 3)...)
	var k KRAC160KRAClassicC160
	if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
		t.Fatalf("two target bars must return nil, got %+v", got)
	}
}

func TestKRAC160KRAClassicC160RejectsInvalidInput(t *testing.T) {
	cases := []struct {
		name   string
		mutate func([]domain.Bar) []domain.Bar
	}{
		{"nan price", func(b []domain.Bar) []domain.Bar { b[0].Close = math.NaN(); return b }},
		{"infinite price", func(b []domain.Bar) []domain.Bar { b[0].High = math.Inf(1); return b }},
		{"zero price", func(b []domain.Bar) []domain.Bar { b[0].Low = 0; return b }},
		{"negative price", func(b []domain.Bar) []domain.Bar { b[0].Open = -1; return b }},
		{"out of range price", func(b []domain.Bar) []domain.Bar { b[0].Close = 1e13; return b }},
		{"high below low", func(b []domain.Bar) []domain.Bar { b[0].High, b[0].Low = 1, 2; return b }},
		{"high below close", func(b []domain.Bar) []domain.Bar { b[0].High = b[0].Close - 0.1; return b }},
		{"negative volume", func(b []domain.Bar) []domain.Bar { b[0].Volume = -1; return b }},
		{"duplicate timestamp", func(b []domain.Bar) []domain.Bar { b[1].CloseTime = b[0].CloseTime; return b }},
		{"out of order", func(b []domain.Bar) []domain.Bar {
			b[0].CloseTime, b[1].CloseTime = b[1].CloseTime, b[0].CloseTime
			return b
		}},
		{"empty instrument", func(b []domain.Bar) []domain.Bar { b[0].Instrument = ""; return b }},
	}
	var k KRAC160KRAClassicC160
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := tc.mutate(KRAC160kraC160TestSystematicBars())
			if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
				t.Fatalf("expected nil for %s, got %+v", tc.name, got)
			}
		})
	}
}

func TestKRAC160KRAClassicC160DoesNotMutateInput(t *testing.T) {
	bars := KRAC160kraC160TestSystematicBars()
	before := append([]domain.Bar(nil), bars...)
	var k KRAC160KRAClassicC160
	_ = k.Evaluate(bars, "BTCUSDT")
	if !reflect.DeepEqual(bars, before) {
		t.Fatal("Evaluate modified the input bars")
	}
}

func TestKRAC160KRAClassicC160Deterministic(t *testing.T) {
	bars := KRAC160kraC160TestSystematicBars()
	var k KRAC160KRAClassicC160
	a := k.Evaluate(bars, "BTCUSDT")
	b := k.Evaluate(bars, "BTCUSDT")
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("repeated evaluation differs: %+v vs %+v", a, b)
	}
}
