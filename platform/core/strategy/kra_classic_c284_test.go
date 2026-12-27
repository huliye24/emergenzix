package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const kraC284TestBase = int64(1_704_067_200_000)

func kraC284TestBars(closes []float64) []domain.Bar {
	bars := make([]domain.Bar, len(closes))
	prev := closes[0]
	for i, c := range closes {
		open := prev
		if i == 0 {
			open = c
		}
		high := math.Max(open, c) + 0.5
		low := math.Min(open, c) - 0.5
		bars[i] = domain.Bar{
			Instrument: "TEST",
			Interval:   "1h",
			OpenTime:   kraC284TestBase + int64(i)*3_600_000,
			CloseTime:  kraC284TestBase + int64(i+1)*3_600_000,
			Open:       open,
			High:       high,
			Low:        low,
			Close:      c,
			Volume:     1,
		}
		prev = c
	}
	return bars
}

func kraC284TestWeakRally() []domain.Bar {
	closes := make([]float64, 25)
	for i := 0; i <= 22; i++ {
		closes[i] = 200 - 2*float64(i)
	}
	closes[23] = 159
	closes[24] = 154
	return kraC284TestBars(closes)
}

func TestKRA594KRAClassicC284WeakRallyShort(t *testing.T) {
	c := &KRAClassicC284{}
	got := c.Evaluate(kraC284TestWeakRally(), "TEST")
	if got == nil {
		t.Fatal("expected short entry after weak-asset rally")
	}
	if got.Kind != domain.DecisionEnter || got.Side != domain.Short {
		t.Fatalf("unexpected kind/side: %+v", got)
	}
	if got.Instrument != "TEST" || got.RiskUSDT != 0 {
		t.Fatalf("unexpected instrument/risk: %+v", got)
	}
	if got.Reason != "C284 WeakAssetRallyShort" || got.Confidence != 0.60 {
		t.Fatalf("unexpected reason/confidence: %+v", got)
	}
}

func TestKRA594KRAClassicC284Baselines(t *testing.T) {
	c := &KRAClassicC284{}
	t.Run("strong asset rally is not shorted", func(t *testing.T) {
		closes := make([]float64, 25)
		for i := 0; i <= 22; i++ {
			closes[i] = 100 + 2*float64(i)
		}
		closes[23] = 147
		closes[24] = 142
		if got := c.Evaluate(kraC284TestBars(closes), "TEST"); got != nil {
			t.Fatalf("expected nil for strong asset, got %+v", got)
		}
	})
	t.Run("pure downtrend without rally is not shorted", func(t *testing.T) {
		closes := make([]float64, 25)
		for i := range closes {
			closes[i] = 200 - 2*float64(i)
		}
		if got := c.Evaluate(kraC284TestBars(closes), "TEST"); got != nil {
			t.Fatalf("expected nil for trend baseline, got %+v", got)
		}
	})
	t.Run("rally still running is not shorted", func(t *testing.T) {
		closes := make([]float64, 25)
		for i := 0; i <= 22; i++ {
			closes[i] = 200 - 2*float64(i)
		}
		closes[23] = 159
		closes[24] = 160
		if got := c.Evaluate(kraC284TestBars(closes), "TEST"); got != nil {
			t.Fatalf("expected nil while rally continues, got %+v", got)
		}
	})
}

func TestKRA594KRAClassicC284InsufficientAndInvalid(t *testing.T) {
	c := &KRAClassicC284{}
	if got := c.Evaluate(nil, "TEST"); got != nil {
		t.Fatalf("expected nil for empty bars, got %+v", got)
	}
	if got := c.Evaluate(kraC284TestWeakRally()[:24], "TEST"); got != nil {
		t.Fatalf("expected nil for 24 bars, got %+v", got)
	}
	cases := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{"nan close", func(b []domain.Bar) { b[24].Close = math.NaN() }},
		{"inf high", func(b []domain.Bar) { b[24].High = math.Inf(1) }},
		{"high below low", func(b []domain.Bar) { b[10].High = b[10].Low - 1 }},
		{"negative volume", func(b []domain.Bar) { b[10].Volume = -1 }},
		{"non-positive price", func(b []domain.Bar) { b[10].Open = 0 }},
		{"overlapping times", func(b []domain.Bar) { b[10].OpenTime = b[9].OpenTime }},
		{"duplicate close time", func(b []domain.Bar) { b[10].CloseTime = b[9].CloseTime }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := kraC284TestWeakRally()
			tc.mutate(bars)
			if got := c.Evaluate(bars, "TEST"); got != nil {
				t.Fatalf("expected nil for invalid bars, got %+v", got)
			}
		})
	}
}

func TestKRA594KRAClassicC284DeterministicAndInputStable(t *testing.T) {
	c := &KRAClassicC284{}
	bars := kraC284TestWeakRally()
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
