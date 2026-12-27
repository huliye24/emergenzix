package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func kraC217TestSeries(closes []float64) []domain.Bar {
	bars := make([]domain.Bar, len(closes))
	for i, closePrice := range closes {
		open := closePrice
		if i > 0 {
			open = closes[i-1]
		}
		bars[i] = domain.Bar{
			Open:      open,
			High:      math.Max(open, closePrice) + 1,
			Low:       math.Min(open, closePrice) - 0.5,
			Close:     closePrice,
			Volume:    1,
			CloseTime: int64(i+1) * 1000,
		}
	}
	return bars
}

func kraC217TestRangeBase() []float64 {
	closes := make([]float64, 0, 31)
	for i := 0; i < 17; i++ {
		closes = append(closes, 100)
	}
	return closes
}

func kraC217TestOversoldRecovery() []domain.Bar {
	closes := kraC217TestRangeBase()
	for i := 0; i < 13; i++ {
		closes = append(closes, 99-float64(i))
	}
	closes = append(closes, 97)
	return kraC217TestSeries(closes)
}

func kraC217TestOverboughtRecovery() []domain.Bar {
	closes := kraC217TestRangeBase()
	for i := 0; i < 13; i++ {
		closes = append(closes, 101+float64(i))
	}
	closes = append(closes, 103)
	return kraC217TestSeries(closes)
}

func kraC217TestTrendBase(rising bool) []float64 {
	closes := kraC217TestRangeBase()
	for i := 0; i < 13; i++ {
		if rising {
			closes = append(closes, 101+float64(i))
		} else {
			closes = append(closes, 99-float64(i))
		}
	}
	return closes
}

func kraC217TestDecision(t *testing.T, d *domain.Decision, side domain.Side, reason string) {
	t.Helper()
	if d == nil {
		t.Fatalf("expected decision, got nil")
	}
	if d.Kind != domain.DecisionEnter || d.Side != side || d.Instrument != "TEST" {
		t.Fatalf("unexpected decision: %+v", d)
	}
	if d.RiskUSDT != 0 || d.Confidence != 1.0 || d.Reason != reason {
		t.Fatalf("unexpected risk/confidence/reason: %+v", d)
	}
}

func TestKRA532KRAClassicC217OversoldRecoveryLong(t *testing.T) {
	d := (&KRAClassicC217{}).Evaluate(kraC217TestOversoldRecovery(), "TEST")
	kraC217TestDecision(t, d, domain.Long, "C217 RSI OversoldRecovery")
}

func TestKRA532KRAClassicC217OverboughtRecoveryShort(t *testing.T) {
	d := (&KRAClassicC217{}).Evaluate(kraC217TestOverboughtRecovery(), "TEST")
	kraC217TestDecision(t, d, domain.Short, "C217 RSI OverboughtRecovery")
}

func TestKRA532KRAClassicC217TrendRegimesVetoReversion(t *testing.T) {
	c := &KRAClassicC217{}

	uptrend := kraC217TestTrendBase(true)
	uptrend = append(uptrend, 112)
	if d := c.Evaluate(kraC217TestSeries(uptrend), "TEST"); d != nil {
		t.Fatalf("expected nil in up-trend overbought recovery, got %+v", d)
	}

	downtrend := kraC217TestTrendBase(false)
	downtrend = append(downtrend, 88)
	if d := c.Evaluate(kraC217TestSeries(downtrend), "TEST"); d != nil {
		t.Fatalf("expected nil in down-trend oversold recovery, got %+v", d)
	}
}

func TestKRA532KRAClassicC217NeutralAndFlatNoDecision(t *testing.T) {
	alternating := make([]float64, 0, 31)
	for i := 0; i < 31; i++ {
		if i%2 == 0 {
			alternating = append(alternating, 100)
		} else {
			alternating = append(alternating, 101)
		}
	}
	flat := make([]float64, 31)
	for i := range flat {
		flat[i] = 100
	}
	c := &KRAClassicC217{}
	if d := c.Evaluate(kraC217TestSeries(alternating), "TEST"); d != nil {
		t.Fatalf("expected nil for neutral RSI, got %+v", d)
	}
	if d := c.Evaluate(kraC217TestSeries(flat), "TEST"); d != nil {
		t.Fatalf("expected nil for flat prices, got %+v", d)
	}
}

func TestKRA532KRAClassicC217InsufficientAndInvalidBars(t *testing.T) {
	c := &KRAClassicC217{}
	if d := c.Evaluate(kraC217TestOversoldRecovery()[:30], "TEST"); d != nil {
		t.Fatalf("expected nil for insufficient bars, got %+v", d)
	}
	cases := []struct {
		name   string
		mutate func([]domain.Bar) []domain.Bar
	}{
		{"nan close", func(b []domain.Bar) []domain.Bar { b[len(b)-1].Close = math.NaN(); return b }},
		{"inf high", func(b []domain.Bar) []domain.Bar { b[len(b)-1].High = math.Inf(1); return b }},
		{"high below low", func(b []domain.Bar) []domain.Bar { b[0].High = 90; b[0].Low = 95; return b }},
		{"close above high", func(b []domain.Bar) []domain.Bar { b[len(b)-1].High = 90; return b }},
		{"nonpositive price", func(b []domain.Bar) []domain.Bar { b[len(b)-1].Close = 0; return b }},
		{"negative volume", func(b []domain.Bar) []domain.Bar { b[0].Volume = -1; return b }},
		{"duplicate close time", func(b []domain.Bar) []domain.Bar { b[len(b)-1].CloseTime = b[len(b)-2].CloseTime; return b }},
		{"time goes backwards", func(b []domain.Bar) []domain.Bar { b[len(b)-1].CloseTime = 1; return b }},
		{"mixed zero time", func(b []domain.Bar) []domain.Bar { b[0].CloseTime = 0; return b }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := tc.mutate(kraC217TestOversoldRecovery())
			if d := c.Evaluate(bars, "TEST"); d != nil {
				t.Fatalf("expected nil, got %+v", d)
			}
		})
	}
}

func TestKRA532KRAClassicC217UntimedFixture(t *testing.T) {
	bars := kraC217TestOversoldRecovery()
	for i := range bars {
		bars[i].CloseTime = 0
	}
	d := (&KRAClassicC217{}).Evaluate(bars, "TEST")
	kraC217TestDecision(t, d, domain.Long, "C217 RSI OversoldRecovery")
}

func TestKRA532KRAClassicC217DeterministicAndInputUnchanged(t *testing.T) {
	bars := kraC217TestOversoldRecovery()
	before := append([]domain.Bar(nil), bars...)
	c := &KRAClassicC217{}
	first := c.Evaluate(bars, "TEST")
	second := c.Evaluate(bars, "TEST")
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("non-deterministic result: %+v vs %+v", first, second)
	}
	if !reflect.DeepEqual(bars, before) {
		t.Fatalf("input bars were modified")
	}
}
