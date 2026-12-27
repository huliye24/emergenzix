package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func kraC244TestBar(open, high, low, close, volume float64, ts int64) domain.Bar {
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

// kraC244ProfileBars builds a four-bar profile whose POC bin centre is 100.
func kraC244ProfileBars() []domain.Bar {
	return []domain.Bar{
		kraC244TestBar(90, 90, 90, 90, 1, 1000),
		kraC244TestBar(98, 98, 98, 98, 10, 2000),
		kraC244TestBar(98, 98, 98, 98, 10, 3000),
		kraC244TestBar(106, 106, 106, 106, 1, 4000),
	}
}

func kraC244WithOutcome(crossOpen, crossClose, outcomeOpen, outcomeClose float64) []domain.Bar {
	bars := kraC244ProfileBars()
	bars = append(bars,
		kraC244TestBar(crossOpen, math.Max(crossOpen, crossClose), math.Min(crossOpen, crossClose), crossClose, 5, 5000),
		kraC244TestBar(outcomeOpen, math.Max(outcomeOpen, outcomeClose), math.Min(outcomeOpen, outcomeClose), outcomeClose, 5, 6000),
	)
	return bars
}

func TestKRA555KRAClassicC244EvaluateContinuationAndReversal(t *testing.T) {
	cases := []struct {
		name       string
		bars       []domain.Bar
		wantSide   domain.Side
		wantReason string
	}{
		{"up continuation", kraC244WithOutcome(98, 103, 103, 106), domain.Long, "C244 VolumeProfileContinuation"},
		{"up reversal", kraC244WithOutcome(98, 103, 103, 98), domain.Short, "C244 VolumeProfileReversal"},
		{"down continuation", kraC244WithOutcome(103, 98, 98, 95), domain.Short, "C244 VolumeProfileContinuation"},
		{"down reversal", kraC244WithOutcome(103, 98, 98, 104), domain.Long, "C244 VolumeProfileReversal"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := (&KRAClassicC244{}).Evaluate(tc.bars, "TESTUSDT")
			if d == nil {
				t.Fatalf("expected a decision, got nil")
			}
			if d.Kind != domain.DecisionEnter || d.Side != tc.wantSide ||
				d.Instrument != "TESTUSDT" || d.RiskUSDT != 0 || d.Reason != tc.wantReason {
				t.Fatalf("unexpected decision: %+v", d)
			}
			if math.IsNaN(d.Confidence) || d.Confidence <= 0 || d.Confidence > 1 {
				t.Fatalf("confidence out of range: %v", d.Confidence)
			}
		})
	}
}

func TestKRA555KRAClassicC244EvaluateNoSignal(t *testing.T) {
	c := &KRAClassicC244{}

	// No cross: both bars stay above the POC.
	if d := c.Evaluate(kraC244WithOutcome(103, 104, 104, 105), "TESTUSDT"); d != nil {
		t.Fatalf("expected nil without a cross, got %+v", d)
	}
	// Crossing bar opens exactly at the level, so there is no strict cross.
	if d := c.Evaluate(kraC244WithOutcome(100, 103, 103, 104), "TESTUSDT"); d != nil {
		t.Fatalf("expected nil when open equals the level, got %+v", d)
	}
	// The outcome bar closes exactly at the level: ambiguous, no decision.
	if d := c.Evaluate(kraC244WithOutcome(98, 103, 103, 100), "TESTUSDT"); d != nil {
		t.Fatalf("expected nil when outcome closes at the level, got %+v", d)
	}
	// Fewer than six bars: not enough evidence.
	if d := c.Evaluate(kraC244ProfileBars(), "TESTUSDT"); d != nil {
		t.Fatalf("expected nil for insufficient bars, got %+v", d)
	}
	// Zero profile volume: no actual volume to build a region.
	zeroVolume := kraC244ProfileBars()
	for i := range zeroVolume {
		zeroVolume[i].Volume = 0
	}
	zeroVolume = append(zeroVolume,
		kraC244TestBar(98, 103, 98, 103, 5, 5000),
		kraC244TestBar(103, 106, 103, 106, 5, 6000))
	if d := c.Evaluate(zeroVolume, "TESTUSDT"); d != nil {
		t.Fatalf("expected nil with zero profile volume, got %+v", d)
	}
	// Flat profile prices give a zero-width range.
	flat := []domain.Bar{
		kraC244TestBar(100, 100, 100, 100, 1, 1000),
		kraC244TestBar(100, 100, 100, 100, 1, 2000),
		kraC244TestBar(100, 100, 100, 100, 1, 3000),
		kraC244TestBar(100, 100, 100, 100, 1, 4000),
		kraC244TestBar(99, 101, 99, 101, 1, 5000),
		kraC244TestBar(101, 103, 101, 103, 1, 6000),
	}
	if d := c.Evaluate(flat, "TESTUSDT"); d != nil {
		t.Fatalf("expected nil for a zero-width profile, got %+v", d)
	}
}

func TestKRA555KRAClassicC244EvaluateRejectsInvalidInput(t *testing.T) {
	c := &KRAClassicC244{}
	base := kraC244WithOutcome(98, 103, 103, 106)

	tests := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{"non-finite close", func(b []domain.Bar) { b[2].Close = math.NaN() }},
		{"infinite volume", func(b []domain.Bar) { b[1].Volume = math.Inf(1) }},
		{"high below low", func(b []domain.Bar) { b[0].High, b[0].Low = 90, 91 }},
		{"non-positive price", func(b []domain.Bar) { b[3].Close = 0 }},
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

func TestKRA555KRAClassicC244EvaluateDeterministicAndImmutable(t *testing.T) {
	bars := kraC244WithOutcome(98, 103, 103, 106)
	before := append([]domain.Bar(nil), bars...)
	c := &KRAClassicC244{}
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
