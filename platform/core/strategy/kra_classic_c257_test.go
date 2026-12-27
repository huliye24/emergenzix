package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const kraC257TestBase = int64(1_704_067_200_000)

func kraC257TestBars(closes []float64) []domain.Bar {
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
			OpenTime:   kraC257TestBase + int64(i)*3_600_000,
			CloseTime:  kraC257TestBase + int64(i+1)*3_600_000,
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

// kraC257TestSeries builds 16 rising prefix bars followed by the given tail.
// The prefix closes rise by two per bar, giving a 10-bar ATR of exactly 3.
func kraC257TestSeries(tail ...float64) []float64 {
	closes := make([]float64, 0, 16+len(tail))
	for i := 0; i <= 15; i++ {
		closes = append(closes, 100+2*float64(i))
	}
	return append(closes, tail...)
}

func TestKRA572KRAClassicC257ShallowPullbackLong(t *testing.T) {
	c := &KRAClassicC257{}
	got := c.Evaluate(kraC257TestBars(kraC257TestSeries(131, 130.5, 130.6, 132)), "TEST")
	if got == nil {
		t.Fatal("expected long entry after shallow pullback")
	}
	if got.Kind != domain.DecisionEnter || got.Side != domain.Long {
		t.Fatalf("unexpected kind/side: %+v", got)
	}
	if got.Instrument != "TEST" || got.RiskUSDT != 0 {
		t.Fatalf("unexpected instrument/risk: %+v", got)
	}
	if got.Reason != "C257 StrongAssetShallowPullback" || got.Confidence != 0.60 {
		t.Fatalf("unexpected reason/confidence: %+v", got)
	}
}

func TestKRA572KRAClassicC257DepthBoundary(t *testing.T) {
	c := &KRAClassicC257{}
	t.Run("exactly half ATR is shallow", func(t *testing.T) {
		got := c.Evaluate(kraC257TestBars(kraC257TestSeries(131, 129.5, 130, 132)), "TEST")
		if got == nil || got.Side != domain.Long {
			t.Fatalf("expected long at exact shallow boundary, got %+v", got)
		}
	})
	t.Run("above half ATR is rejected", func(t *testing.T) {
		if got := c.Evaluate(kraC257TestBars(kraC257TestSeries(131, 129.4, 130, 132)), "TEST"); got != nil {
			t.Fatalf("expected nil above shallow boundary, got %+v", got)
		}
	})
}

func TestKRA572KRAClassicC257Baselines(t *testing.T) {
	c := &KRAClassicC257{}
	t.Run("deep pullback is rejected", func(t *testing.T) {
		if got := c.Evaluate(kraC257TestBars(kraC257TestSeries(135, 128, 129, 136)), "TEST"); got != nil {
			t.Fatalf("expected nil for deep pullback, got %+v", got)
		}
	})
	t.Run("direct breakout is rejected", func(t *testing.T) {
		if got := c.Evaluate(kraC257TestBars(kraC257TestSeries(131, 132, 133, 136)), "TEST"); got != nil {
			t.Fatalf("expected nil for direct breakout, got %+v", got)
		}
	})
	t.Run("weak asset prefix is rejected", func(t *testing.T) {
		closes := make([]float64, 0, 20)
		for i := 0; i <= 15; i++ {
			closes = append(closes, 200-2*float64(i))
		}
		closes = append(closes, 171, 170.5, 170.6, 172)
		if got := c.Evaluate(kraC257TestBars(closes), "TEST"); got != nil {
			t.Fatalf("expected nil for non-strong asset, got %+v", got)
		}
	})
	t.Run("trigger must reclaim the window peak", func(t *testing.T) {
		if got := c.Evaluate(kraC257TestBars(kraC257TestSeries(131, 130.5, 130.6, 130.9)), "TEST"); got != nil {
			t.Fatalf("expected nil without peak reclaim, got %+v", got)
		}
	})
	t.Run("trigger must be an up bar", func(t *testing.T) {
		if got := c.Evaluate(kraC257TestBars(kraC257TestSeries(131, 130.5, 131, 130)), "TEST"); got != nil {
			t.Fatalf("expected nil for down trigger bar, got %+v", got)
		}
	})
}

func TestKRA572KRAClassicC257ExAnteATR(t *testing.T) {
	c := &KRAClassicC257{}
	// Depth is 1.6, above half of the ex-ante ATR(3), so the pullback must be
	// rejected even though the pullback bar has a huge wick that would inflate
	// an ATR computed after the pullback began.
	bars := kraC257TestBars(kraC257TestSeries(131, 129.4, 130, 132))
	bars[17].High = 300
	bars[17].Low = 100
	if got := c.Evaluate(bars, "TEST"); got != nil {
		t.Fatalf("expected nil with ex-ante ATR, got %+v", got)
	}
}

func TestKRA572KRAClassicC257InsufficientAndInvalid(t *testing.T) {
	c := &KRAClassicC257{}
	if got := c.Evaluate(nil, "TEST"); got != nil {
		t.Fatalf("expected nil for empty bars, got %+v", got)
	}
	if got := c.Evaluate(kraC257TestBars(kraC257TestSeries(131, 130.5, 130.6, 132))[:14], "TEST"); got != nil {
		t.Fatalf("expected nil for 14 bars, got %+v", got)
	}
	cases := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{"nan close", func(b []domain.Bar) { b[19].Close = math.NaN() }},
		{"inf high", func(b []domain.Bar) { b[19].High = math.Inf(1) }},
		{"high below low", func(b []domain.Bar) { b[10].High = b[10].Low - 1 }},
		{"negative volume", func(b []domain.Bar) { b[10].Volume = -1 }},
		{"non-positive price", func(b []domain.Bar) { b[10].Open = 0 }},
		{"overlapping times", func(b []domain.Bar) { b[10].OpenTime = b[9].OpenTime }},
		{"duplicate close time", func(b []domain.Bar) { b[10].CloseTime = b[9].CloseTime }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := kraC257TestBars(kraC257TestSeries(131, 130.5, 130.6, 132))
			tc.mutate(bars)
			if got := c.Evaluate(bars, "TEST"); got != nil {
				t.Fatalf("expected nil for invalid bars, got %+v", got)
			}
		})
	}
}

func TestKRA572KRAClassicC257DeterministicAndInputStable(t *testing.T) {
	c := &KRAClassicC257{}
	bars := kraC257TestBars(kraC257TestSeries(131, 130.5, 130.6, 132))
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
