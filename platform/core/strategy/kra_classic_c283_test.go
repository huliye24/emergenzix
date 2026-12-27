package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const kraC283TestBase = int64(1_704_067_200_000)

func kraC283TestBars(closes []float64) []domain.Bar {
	bars := make([]domain.Bar, len(closes))
	prev := closes[0]
	for i, c := range closes {
		open := prev
		if i == 0 {
			open = c
		}
		bars[i] = domain.Bar{
			Instrument: "TEST",
			Interval:   "1h",
			OpenTime:   kraC283TestBase + int64(i)*3_600_000,
			CloseTime:  kraC283TestBase + int64(i+1)*3_600_000,
			Open:       open,
			High:       math.Max(open, c) + 0.5,
			Low:        math.Min(open, c) - 0.5,
			Close:      c,
			Volume:     1,
		}
		prev = c
	}
	return bars
}

func kraC283TestTrendCloses(last float64) []float64 {
	closes := make([]float64, 16)
	closes[0] = 100
	for i := 1; i <= 14; i++ {
		closes[i] = 100 + 3*float64(i)
	}
	closes[15] = last
	return closes
}

func TestKRA595KRAClassicC283TrendWeakExit(t *testing.T) {
	c := &KRAClassicC283{}
	t.Run("mild pullback holds", func(t *testing.T) {
		if got := c.Evaluate(kraC283TestBars(kraC283TestTrendCloses(140)), "TEST"); got != nil {
			t.Fatalf("expected nil for mild pullback in trend, got %+v", got)
		}
	})
	t.Run("large pullback exits long", func(t *testing.T) {
		got := c.Evaluate(kraC283TestBars(kraC283TestTrendCloses(134)), "TEST")
		if got == nil {
			t.Fatal("expected exit for large pullback in trend")
		}
		if got.Kind != domain.DecisionExit || got.Side != domain.Long {
			t.Fatalf("unexpected kind/side: %+v", got)
		}
		if got.Instrument != "TEST" || got.RiskUSDT != 0 {
			t.Fatalf("unexpected instrument/risk: %+v", got)
		}
		if got.Reason != "C283 TrendRegimeWeakExit" || got.Confidence != 0.55 {
			t.Fatalf("unexpected reason/confidence: %+v", got)
		}
	})
	t.Run("large bounce exits short", func(t *testing.T) {
		closes := make([]float64, 16)
		closes[0] = 200
		for i := 1; i <= 14; i++ {
			closes[i] = 200 - 3*float64(i)
		}
		closes[15] = 166
		got := c.Evaluate(kraC283TestBars(closes), "TEST")
		if got == nil || got.Kind != domain.DecisionExit || got.Side != domain.Short {
			t.Fatalf("expected short exit in down-trend, got %+v", got)
		}
		if got.Reason != "C283 TrendRegimeWeakExit" {
			t.Fatalf("unexpected reason: %+v", got)
		}
	})
}

func TestKRA595KRAClassicC283RangeStrongExit(t *testing.T) {
	c := &KRAClassicC283{}
	closes := make([]float64, 16)
	closes[0] = 100
	for i := 1; i <= 14; i++ {
		if i%2 == 1 {
			closes[i] = 102
		} else {
			closes[i] = 100
		}
	}
	closes[15] = 101
	got := c.Evaluate(kraC283TestBars(closes), "TEST")
	if got == nil {
		t.Fatal("expected prompt exit in range regime")
	}
	if got.Kind != domain.DecisionExit || got.Side != domain.Short {
		t.Fatalf("unexpected kind/side: %+v", got)
	}
	if got.Reason != "C283 RangeRegimeStrongExit" || got.Confidence != 0.65 {
		t.Fatalf("unexpected reason/confidence: %+v", got)
	}
}

func TestKRA595KRAClassicC283FlatAndInsufficient(t *testing.T) {
	c := &KRAClassicC283{}
	if got := c.Evaluate(nil, "TEST"); got != nil {
		t.Fatalf("expected nil for empty bars, got %+v", got)
	}
	if got := c.Evaluate(kraC283TestBars(kraC283TestTrendCloses(134))[:15], "TEST"); got != nil {
		t.Fatalf("expected nil for 15 bars, got %+v", got)
	}
	flat := make([]float64, 16)
	for i := range flat {
		flat[i] = 100
	}
	if got := c.Evaluate(kraC283TestBars(flat), "TEST"); got != nil {
		t.Fatalf("expected nil for zero path, got %+v", got)
	}
}

func TestKRA595KRAClassicC283InvalidBars(t *testing.T) {
	c := &KRAClassicC283{}
	cases := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{"nan close", func(b []domain.Bar) { b[14].Close = math.NaN() }},
		{"inf high", func(b []domain.Bar) { b[14].High = math.Inf(1) }},
		{"high below low", func(b []domain.Bar) { b[10].High = b[10].Low - 1 }},
		{"negative volume", func(b []domain.Bar) { b[10].Volume = -1 }},
		{"non-positive price", func(b []domain.Bar) { b[10].Open = 0 }},
		{"overlapping times", func(b []domain.Bar) { b[10].OpenTime = b[9].OpenTime }},
		{"duplicate close time", func(b []domain.Bar) { b[10].CloseTime = b[9].CloseTime }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := kraC283TestBars(kraC283TestTrendCloses(134))
			tc.mutate(bars)
			if got := c.Evaluate(bars, "TEST"); got != nil {
				t.Fatalf("expected nil for invalid bars, got %+v", got)
			}
		})
	}
}

func TestKRA595KRAClassicC283DeterministicAndInputStable(t *testing.T) {
	c := &KRAClassicC283{}
	bars := kraC283TestBars(kraC283TestTrendCloses(134))
	before := append([]domain.Bar(nil), bars...)
	first := c.Evaluate(bars, "TEST")
	second := c.Evaluate(bars, "TEST")
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("evaluation is not deterministic: %+v vs %+v", first, second)
	}
	if !reflect.DeepEqual(bars, before) {
		t.Fatalf("input bars were modified")
	}
}
