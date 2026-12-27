package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func kraC252TestBar(price float64, ts int64) domain.Bar {
	return domain.Bar{
		Instrument: "TESTUSDT",
		Interval:   "1h",
		OpenTime:   ts - 1,
		CloseTime:  ts,
		Open:       price,
		High:       price + 1,
		Low:        price - 1,
		Close:      price,
		Volume:     100,
	}
}

func kraC252BarsFromCloses(closes []float64) []domain.Bar {
	bars := make([]domain.Bar, len(closes))
	for i, c := range closes {
		bars[i] = kraC252TestBar(c, int64(1000*(i+1)))
	}
	return bars
}

// kraC252RisingCloses builds a range followed by a deterministic uptrend.
func kraC252RisingCloses() []float64 {
	closes := make([]float64, 30)
	for i := 0; i < 20; i++ {
		closes[i] = 100 + float64(i%2)
	}
	for i := 20; i < 30; i++ {
		closes[i] = 102 + float64(i-20)
	}
	return closes
}

func kraC252MirrorCloses(closes []float64) []float64 {
	out := make([]float64, len(closes))
	for i, c := range closes {
		out[i] = 300 - c
	}
	return out
}

func TestKRA562KRAClassicC252EvaluateLong(t *testing.T) {
	bars := kraC252BarsFromCloses(kraC252RisingCloses())
	d := (&KRAClassicC252{}).Evaluate(bars, "TESTUSDT")
	if d == nil {
		t.Fatalf("expected a long decision, got nil")
	}
	if d.Kind != domain.DecisionEnter || d.Side != domain.Long || d.RiskUSDT != 0 ||
		d.Instrument != "TESTUSDT" || d.Reason != "C252 StateConditionalLong" {
		t.Fatalf("unexpected decision: %+v", d)
	}
	entry := bars[len(bars)-1].Close
	if !(d.Stop > 0 && d.Stop < entry) {
		t.Fatalf("long stop must be below entry and positive, got %v(entry %v)", d.Stop, entry)
	}
	if math.IsNaN(d.Confidence) || d.Confidence <= 0 || d.Confidence > 1 {
		t.Fatalf("confidence out of range: %v", d.Confidence)
	}
}

func TestKRA562KRAClassicC252EvaluateShort(t *testing.T) {
	bars := kraC252BarsFromCloses(kraC252MirrorCloses(kraC252RisingCloses()))
	d := (&KRAClassicC252{}).Evaluate(bars, "TESTUSDT")
	if d == nil {
		t.Fatalf("expected a short decision, got nil")
	}
	if d.Kind != domain.DecisionEnter || d.Side != domain.Short || d.RiskUSDT != 0 ||
		d.Instrument != "TESTUSDT" || d.Reason != "C252 StateConditionalShort" {
		t.Fatalf("unexpected decision: %+v", d)
	}
	entry := bars[len(bars)-1].Close
	if !(d.Stop > entry) {
		t.Fatalf("short stop must be above entry, got %v(entry %v)", d.Stop, entry)
	}
	if math.IsNaN(d.Confidence) || d.Confidence <= 0 || d.Confidence > 1 {
		t.Fatalf("confidence out of range: %v", d.Confidence)
	}
}

func TestKRA562KRAClassicC252EvaluateNoSignal(t *testing.T) {
	c := &KRAClassicC252{}

	// Range-only oscillation: the current state is range, so no direction.
	rangeCloses := make([]float64, 30)
	for i := range rangeCloses {
		rangeCloses[i] = 100 + float64(i%2)
	}
	if d := c.Evaluate(kraC252BarsFromCloses(rangeCloses), "TESTUSDT"); d != nil {
		t.Fatalf("expected nil in a range state, got %+v", d)
	}

	// Steady trend with no state contrast: conditional mean equals the
	// unconditional baseline, so the ablation gate rejects the signal.
	steady := make([]float64, 30)
	for i := range steady {
		steady[i] = 100 + float64(i)
	}
	if d := c.Evaluate(kraC252BarsFromCloses(steady), "TESTUSDT"); d != nil {
		t.Fatalf("expected nil when ablation shows no edge, got %+v", d)
	}

	// Fewer than the minimum number of bars.
	if d := c.Evaluate(kraC252BarsFromCloses(kraC252RisingCloses()[:13]), "TESTUSDT"); d != nil {
		t.Fatalf("expected nil for insufficient bars, got %+v", d)
	}
}

func TestKRA562KRAClassicC252EvaluateRejectsInvalidInput(t *testing.T) {
	c := &KRAClassicC252{}
	base := kraC252BarsFromCloses(kraC252RisingCloses())

	tests := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{"non-finite close", func(b []domain.Bar) { b[10].Close = math.NaN() }},
		{"infinite high", func(b []domain.Bar) { b[1].High = math.Inf(1) }},
		{"high below low", func(b []domain.Bar) { b[0].High, b[0].Low = 99, 101 }},
		{"non-positive price", func(b []domain.Bar) { b[0].Open = 0 }},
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

func TestKRA562KRAClassicC252EvaluateDeterministicAndImmutable(t *testing.T) {
	bars := kraC252BarsFromCloses(kraC252RisingCloses())
	before := append([]domain.Bar(nil), bars...)
	c := &KRAClassicC252{}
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
