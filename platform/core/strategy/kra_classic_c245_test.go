package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func kraC245TestBar(open, high, low, close, volume float64, ts int64) domain.Bar {
	return domain.Bar{
		Instrument: "TESTUSDT",
		Interval:   "1h",
		OpenTime:   ts - 1,
		CloseTime:  ts,
		Open:       open,
		High:       high,
		Low:        low,
		Close:      close,
		Volume:     volume,
	}
}

func kraC245BaseBars() []domain.Bar {
	bars := make([]domain.Bar, 0, kraC245VolumeWindow+1)
	for i := 0; i < kraC245VolumeWindow; i++ {
		bars = append(bars, kraC245TestBar(100, 100, 100, 100, 10, int64(1000*(i+1))))
	}
	return bars
}

func kraC245WithCurrent(open, high, low, close, volume float64) []domain.Bar {
	bars := kraC245BaseBars()
	return append(bars, kraC245TestBar(open, high, low, close, volume, 6000))
}

func TestKRA561KRAClassicC245EvaluateLongAndShort(t *testing.T) {
	long := (&KRAClassicC245{}).Evaluate(kraC245WithCurrent(100, 103, 100, 102, 20), "TESTUSDT")
	if long == nil || long.Kind != domain.DecisionEnter || long.Side != domain.Long ||
		long.Instrument != "TESTUSDT" || long.RiskUSDT != 0 || long.Reason != "C245 MomentumLong" {
		t.Fatalf("unexpected long decision: %+v", long)
	}
	if math.IsNaN(long.Confidence) || long.Confidence <= 0 || long.Confidence > 1 {
		t.Fatalf("long confidence out of range: %v", long.Confidence)
	}

	short := (&KRAClassicC245{}).Evaluate(kraC245WithCurrent(100, 100, 97, 98, 20), "TESTUSDT")
	if short == nil || short.Kind != domain.DecisionEnter || short.Side != domain.Short ||
		short.Instrument != "TESTUSDT" || short.RiskUSDT != 0 || short.Reason != "C245 MomentumShort" {
		t.Fatalf("unexpected short decision: %+v", short)
	}
	if math.IsNaN(short.Confidence) || short.Confidence <= 0 || short.Confidence > 1 {
		t.Fatalf("short confidence out of range: %v", short.Confidence)
	}
}

func TestKRA561KRAClassicC245EvaluateNoSignalAndFalseBreakout(t *testing.T) {
	c := &KRAClassicC245{}
	cases := []struct {
		name string
		bars []domain.Bar
	}{
		{"volume below threshold", kraC245WithCurrent(100, 103, 100, 102, 14.99)},
		{"price advance below threshold", kraC245WithCurrent(100, 101, 100, 100.1, 20)},
		{"long false breakout", kraC245WithCurrent(100, 103, 100, 100, 20)},
		{"short false breakout", kraC245WithCurrent(100, 100, 97, 100, 20)},
		{"no volume and no advance", kraC245WithCurrent(100, 100, 100, 100, 10)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if d := c.Evaluate(tc.bars, "TESTUSDT"); d != nil {
				t.Fatalf("expected nil, got %+v", d)
			}
		})
	}

	// Fewer than six bars: insufficient evidence.
	if d := c.Evaluate(kraC245BaseBars(), "TESTUSDT"); d != nil {
		t.Fatalf("expected nil for insufficient bars, got %+v", d)
	}
}

func TestKRA561KRAClassicC245EvaluateVolumeBoundary(t *testing.T) {
	c := &KRAClassicC245{}
	// Exactly 1.5x the prior average volume must pass the frozen criterion.
	atThreshold := c.Evaluate(kraC245WithCurrent(100, 103, 100, 102.5, 15), "TESTUSDT")
	if atThreshold == nil || atThreshold.Side != domain.Long {
		t.Fatalf("expected long at exact volume threshold, got %+v", atThreshold)
	}
	// Just below the frozen price-advance threshold must fail.
	belowAdvance := c.Evaluate(kraC245WithCurrent(100, 103, 100, 100.199, 20), "TESTUSDT")
	if belowAdvance != nil {
		t.Fatalf("expected nil just below advance threshold, got %+v", belowAdvance)
	}
}

func TestKRA561KRAClassicC245EvaluateRejectsInvalidInput(t *testing.T) {
	c := &KRAClassicC245{}
	base := kraC245WithCurrent(100, 103, 100, 102, 20)

	tests := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{"non-finite close", func(b []domain.Bar) { b[2].Close = math.NaN() }},
		{"infinite high", func(b []domain.Bar) { b[1].High = math.Inf(1) }},
		{"high below low", func(b []domain.Bar) { b[0].High, b[0].Low = 99, 101 }},
		{"non-positive price", func(b []domain.Bar) { b[0].Close = 0 }},
		{"negative volume", func(b []domain.Bar) { b[1].Volume = -1 }},
		{"out-of-order timestamps", func(b []domain.Bar) { b[1].CloseTime = b[0].CloseTime }},
		{"open time not before close", func(b []domain.Bar) { b[0].OpenTime = b[0].CloseTime }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bars := append([]domain.Bar(nil), base...)
			tc.mutate(bars)
			if d := c.Evaluate(bars, "TESTUSDT"); d != nil {
				t.Fatalf("expected nil for invalid input, got %+v", d)
			}
		})
	}
}

func TestKRA561KRAClassicC245EvaluateDeterministicAndImmutable(t *testing.T) {
	bars := kraC245WithCurrent(100, 103, 100, 102, 20)
	before := append([]domain.Bar(nil), bars...)
	c := &KRAClassicC245{}
	first := c.Evaluate(bars, "TESTUSDT")
	second := c.Evaluate(bars, "TESTUSDT")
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
