package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func KRAC154kraC154TestBar(instrument string, index int64, open, high, low, close, volume float64) domain.Bar {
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

// kraC154TestPrior returns three frozen quiet bars with high 101 / low 99,
// prior span 2 and average bar range 2.
func KRAC154kraC154TestPrior(instrument string) []domain.Bar {
	return []domain.Bar{
		KRAC154kraC154TestBar(instrument, 0, 100, 101, 99, 100, 100),
		KRAC154kraC154TestBar(instrument, 1, 100, 101, 99, 100, 100),
		KRAC154kraC154TestBar(instrument, 2, 100, 101, 99, 100, 100),
	}
}

func TestKRAC154KRAClassicC154LongExpansionBreakout(t *testing.T) {
	bars := append(KRAC154kraC154TestPrior("BTCUSDT"), KRAC154kraC154TestBar("BTCUSDT", 3, 100, 103, 100, 102.8, 200))
	var k KRAC154KRAClassicC154
	got := k.Evaluate(bars, "BTCUSDT")
	if got == nil {
		t.Fatal("expected long breakout decision, got nil")
	}
	if got.Kind != domain.DecisionEnter || got.Side != domain.Long {
		t.Fatalf("unexpected kind/side: %v/%v", got.Kind, got.Side)
	}
	if got.Instrument != "BTCUSDT" || got.RiskUSDT != 0 {
		t.Fatalf("unexpected instrument/risk: %q/%v", got.Instrument, got.RiskUSDT)
	}
	if got.Reason != "C154 VolExpansionBreakout" {
		t.Fatalf("unexpected reason: %q", got.Reason)
	}
	if got.Confidence < 0 || got.Confidence > 1 {
		t.Fatalf("confidence out of range: %v", got.Confidence)
	}
}

func TestKRAC154KRAClassicC154ShortExpansionBreakout(t *testing.T) {
	bars := append(KRAC154kraC154TestPrior("BTCUSDT"), KRAC154kraC154TestBar("BTCUSDT", 3, 100, 100, 97, 97.2, 200))
	var k KRAC154KRAClassicC154
	got := k.Evaluate(bars, "BTCUSDT")
	if got == nil {
		t.Fatal("expected short breakout decision, got nil")
	}
	if got.Side != domain.Short || got.Kind != domain.DecisionEnter {
		t.Fatalf("unexpected kind/side: %v/%v", got.Kind, got.Side)
	}
}

func TestKRAC154KRAClassicC154NoBreakout(t *testing.T) {
	// Expands (range 2.5 > prior average 2) but closes inside the band.
	bars := append(KRAC154kraC154TestPrior("BTCUSDT"), KRAC154kraC154TestBar("BTCUSDT", 3, 100, 102, 99.5, 101.5, 200))
	var k KRAC154KRAClassicC154
	if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
		t.Fatalf("expected nil without breakout, got %+v", got)
	}
}

func TestKRAC154KRAClassicC154RequiresExpansion(t *testing.T) {
	// Closes above the prior high but the bar range (0.3) is narrower than the
	// frozen prior average range (2), so it is not a volatility expansion.
	bars := append(KRAC154kraC154TestPrior("BTCUSDT"), KRAC154kraC154TestBar("BTCUSDT", 3, 104.9, 105.1, 104.8, 105.05, 200))
	var k KRAC154KRAClassicC154
	if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
		t.Fatalf("expected nil without expansion, got %+v", got)
	}
}

func TestKRAC154KRAClassicC154BaselineComparison(t *testing.T) {
	prior := KRAC154kraC154TestPrior("BTCUSDT")
	// Independent reference baseline: simple prior-high breakout with no
	// volatility-expansion requirement.
	baselineSignal := KRAC154kraC154TestBar("BTCUSDT", 3, 102, 102.2, 101.9, 102.1, 200)
	baselineLong := baselineSignal.Close > 101 // prior high of the frozen window
	if !baselineLong {
		t.Fatal("fixture must trigger the independent baseline")
	}
	var k KRAC154KRAClassicC154
	candidate := k.Evaluate(append(prior, baselineSignal), "BTCUSDT")
	if candidate != nil {
		t.Fatalf("candidate must be stricter than baseline without expansion, got %+v", candidate)
	}
	// On a genuine expansion breakout the candidate agrees with the baseline
	// on direction.
	expansion := append(KRAC154kraC154TestPrior("BTCUSDT"), KRAC154kraC154TestBar("BTCUSDT", 3, 100, 103, 100, 102.8, 200))
	if got := k.Evaluate(expansion, "BTCUSDT"); got == nil || got.Side != domain.Long {
		t.Fatalf("expected long agreement with baseline on expansion, got %+v", got)
	}
}

func TestKRAC154KRAClassicC154InsufficientBars(t *testing.T) {
	bars := KRAC154kraC154TestPrior("BTCUSDT") // three prior bars, no signal bar
	var k KRAC154KRAClassicC154
	if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
		t.Fatalf("expected nil with insufficient bars, got %+v", got)
	}
}

func TestKRAC154KRAClassicC154RejectsInvalidInput(t *testing.T) {
	base := func() []domain.Bar {
		return append(KRAC154kraC154TestPrior("BTCUSDT"), KRAC154kraC154TestBar("BTCUSDT", 3, 100, 103, 100, 102.8, 200))
	}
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
		{"wrong instrument", func(b []domain.Bar) []domain.Bar { b[0].Instrument = "ETHUSDT"; return b }},
	}
	var k KRAC154KRAClassicC154
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := tc.mutate(base())
			if got := k.Evaluate(bars, "BTCUSDT"); got != nil {
				t.Fatalf("expected nil for %s, got %+v", tc.name, got)
			}
		})
	}
}

func TestKRAC154KRAClassicC154DoesNotMutateInput(t *testing.T) {
	bars := append(KRAC154kraC154TestPrior("BTCUSDT"), KRAC154kraC154TestBar("BTCUSDT", 3, 100, 103, 100, 102.8, 200))
	before := append([]domain.Bar(nil), bars...)
	var k KRAC154KRAClassicC154
	_ = k.Evaluate(bars, "BTCUSDT")
	if !reflect.DeepEqual(bars, before) {
		t.Fatal("Evaluate modified the input bars")
	}
}

func TestKRAC154KRAClassicC154Deterministic(t *testing.T) {
	bars := append(KRAC154kraC154TestPrior("BTCUSDT"), KRAC154kraC154TestBar("BTCUSDT", 3, 100, 103, 100, 102.8, 200))
	var k KRAC154KRAClassicC154
	a := k.Evaluate(bars, "BTCUSDT")
	b := k.Evaluate(bars, "BTCUSDT")
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("repeated evaluation differs: %+v vs %+v", a, b)
	}
}
