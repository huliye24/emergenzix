package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func KRAC139kraC139TestBar(instrument string, index int64, open, high, low, close, volume float64) domain.Bar {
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

// kraC139TestQuiet returns three quiet bars: range 1, volume 100 each.
func KRAC139kraC139TestQuiet(instrument string) []domain.Bar {
	return []domain.Bar{
		KRAC139kraC139TestBar(instrument, 0, 100, 100.5, 99.5, 100, 100),
		KRAC139kraC139TestBar(instrument, 1, 100, 100.5, 99.5, 100, 100),
		KRAC139kraC139TestBar(instrument, 2, 100, 100.5, 99.5, 100, 100),
	}
}

func KRAC139kraC139TestLongBars() []domain.Bar {
	bars := KRAC139kraC139TestQuiet("BTCUSDT")
	bars = append(bars, KRAC139kraC139TestBar("BTCUSDT", 3, 100, 104.5, 99.8, 104, 300)) // shock
	bars = append(bars, KRAC139kraC139TestBar("BTCUSDT", 4, 104, 105, 103, 104.5, 200))
	return bars
}

func KRAC139kraC139TestShortBars() []domain.Bar {
	bars := KRAC139kraC139TestQuiet("BTCUSDT")
	bars = append(bars, KRAC139kraC139TestBar("BTCUSDT", 3, 100, 100.2, 95.5, 96, 300)) // shock
	bars = append(bars, KRAC139kraC139TestBar("BTCUSDT", 4, 96, 97, 95.8, 95.8, 200))
	return bars
}

func TestKRAC139KRAClassicC139LongContinuation(t *testing.T) {
	var k KRAC139KRAClassicC139
	got := k.Evaluate(KRAC139kraC139TestLongBars(), "BTCUSDT")
	if got == nil {
		t.Fatal("expected long continuation decision, got nil")
	}
	if got.Kind != domain.DecisionEnter || got.Side != domain.Long {
		t.Fatalf("unexpected kind/side: %v/%v", got.Kind, got.Side)
	}
	if got.Instrument != "BTCUSDT" || got.RiskUSDT != 0 {
		t.Fatalf("unexpected instrument/risk: %q/%v", got.Instrument, got.RiskUSDT)
	}
	if got.Reason != "C139 VolumeShockContinue" {
		t.Fatalf("unexpected reason: %q", got.Reason)
	}
	if got.Confidence <= 0 || got.Confidence > 1 {
		t.Fatalf("confidence out of range: %v", got.Confidence)
	}
}

func TestKRAC139KRAClassicC139ShortContinuation(t *testing.T) {
	var k KRAC139KRAClassicC139
	got := k.Evaluate(KRAC139kraC139TestShortBars(), "BTCUSDT")
	if got == nil {
		t.Fatal("expected short continuation decision, got nil")
	}
	if got.Kind != domain.DecisionEnter || got.Side != domain.Short {
		t.Fatalf("unexpected kind/side: %v/%v", got.Kind, got.Side)
	}
}

func TestKRAC139KRAClassicC139RequiresVolumeExpansion(t *testing.T) {
	bars := KRAC139kraC139TestQuiet("BTCUSDT")
	bars = append(bars, KRAC139kraC139TestBar("BTCUSDT", 3, 100, 104.5, 99.8, 104, 150)) // < 2x
	bars = append(bars, KRAC139kraC139TestBar("BTCUSDT", 4, 104, 105, 103, 104.5, 200))
	var k KRAC139KRAClassicC139
	if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
		t.Fatalf("expected nil without volume expansion, got %+v", got)
	}
}

func TestKRAC139KRAClassicC139RequiresPriceShock(t *testing.T) {
	bars := KRAC139kraC139TestQuiet("BTCUSDT")
	bars = append(bars, KRAC139kraC139TestBar("BTCUSDT", 3, 100, 102, 98, 101, 300)) // 1% < 2%
	bars = append(bars, KRAC139kraC139TestBar("BTCUSDT", 4, 101, 102, 100, 101.5, 200))
	var k KRAC139KRAClassicC139
	if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
		t.Fatalf("expected nil without price shock, got %+v", got)
	}
}

func TestKRAC139KRAClassicC139RequiresConsolidation(t *testing.T) {
	bars := []domain.Bar{
		KRAC139kraC139TestBar("BTCUSDT", 0, 100, 101.5, 98.5, 100, 100),
		KRAC139kraC139TestBar("BTCUSDT", 1, 100, 101.5, 98.5, 100, 100),
		KRAC139kraC139TestBar("BTCUSDT", 2, 100, 101.5, 98.5, 100, 100),
		KRAC139kraC139TestBar("BTCUSDT", 3, 100, 104.5, 99.8, 104, 300),
		KRAC139kraC139TestBar("BTCUSDT", 4, 104, 105, 103, 104.5, 200),
	}
	var k KRAC139KRAClassicC139
	if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
		t.Fatalf("expected nil without prior consolidation, got %+v", got)
	}
}

func TestKRAC139KRAClassicC139RejectsFalseBreakout(t *testing.T) {
	// Shock range 5.5 with low 99.0; latency bar closes back below the shock
	// open while staying above the shock low, so only the close-back condition
	// triggers the rejection.
	bars := KRAC139kraC139TestQuiet("BTCUSDT")
	bars = append(bars, KRAC139kraC139TestBar("BTCUSDT", 3, 100, 104.5, 99.0, 104, 300))
	bars = append(bars, KRAC139kraC139TestBar("BTCUSDT", 4, 104, 104, 99.5, 99.8, 200))
	var k KRAC139KRAClassicC139
	if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
		t.Fatalf("expected nil for false breakout, got %+v", got)
	}
}

func TestKRAC139KRAClassicC139RejectsShockLowUndercut(t *testing.T) {
	bars := KRAC139kraC139TestQuiet("BTCUSDT")
	bars = append(bars, KRAC139kraC139TestBar("BTCUSDT", 3, 100, 104.5, 99.0, 104, 300))
	bars = append(bars, KRAC139kraC139TestBar("BTCUSDT", 4, 104, 104.5, 98.5, 104.2, 200))
	var k KRAC139KRAClassicC139
	if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
		t.Fatalf("expected nil for shock-low undercut, got %+v", got)
	}
}

func TestKRAC139KRAClassicC139InsufficientBars(t *testing.T) {
	bars := KRAC139kraC139TestQuiet("BTCUSDT")
	bars = append(bars, KRAC139kraC139TestBar("BTCUSDT", 3, 100, 104.5, 99.8, 104, 300))
	var k KRAC139KRAClassicC139
	if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
		t.Fatalf("expected nil with no latency bar, got %+v", got)
	}
}

func TestKRAC139KRAClassicC139RejectsInvalidInput(t *testing.T) {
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
		{"zero prior volume", func(b []domain.Bar) []domain.Bar {
			b[0].Volume, b[1].Volume, b[2].Volume = 0, 0, 0
			return b
		}},
		{"duplicate timestamp", func(b []domain.Bar) []domain.Bar { b[1].CloseTime = b[0].CloseTime; return b }},
		{"out of order", func(b []domain.Bar) []domain.Bar {
			b[0].CloseTime, b[1].CloseTime = b[1].CloseTime, b[0].CloseTime
			return b
		}},
		{"wrong instrument", func(b []domain.Bar) []domain.Bar { b[0].Instrument = "ETHUSDT"; return b }},
	}
	var k KRAC139KRAClassicC139
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := tc.mutate(KRAC139kraC139TestLongBars())
			if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
				t.Fatalf("expected nil for %s, got %+v", tc.name, got)
			}
		})
	}
}

func TestKRAC139KRAClassicC139DoesNotMutateInput(t *testing.T) {
	bars := KRAC139kraC139TestLongBars()
	before := append([]domain.Bar(nil), bars...)
	var k KRAC139KRAClassicC139
	_ = k.Evaluate(bars, "BTCUSDT")
	if !reflect.DeepEqual(bars, before) {
		t.Fatal("Evaluate modified the input bars")
	}
}

func TestKRAC139KRAClassicC139Deterministic(t *testing.T) {
	bars := KRAC139kraC139TestLongBars()
	var k KRAC139KRAClassicC139
	a := k.Evaluate(bars, "BTCUSDT")
	b := k.Evaluate(bars, "BTCUSDT")
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("repeated evaluation differs: %+v vs %+v", a, b)
	}
}
