package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func kraC235TestBar(open, high, low, close float64, closeTime int64) domain.Bar {
	return domain.Bar{
		Open:      open,
		High:      high,
		Low:       low,
		Close:     close,
		Volume:    1,
		CloseTime: closeTime,
	}
}

func kraC235TestBase(n int, high, low float64) []domain.Bar {
	bars := make([]domain.Bar, 0, n)
	for i := 0; i < n; i++ {
		bars = append(bars, kraC235TestBar(100, high, low, 100, int64(i+1)*1000))
	}
	return bars
}

func kraC235TestLongFixture() []domain.Bar {
	bars := kraC235TestBase(20, 101, 99)
	bars = append(bars, kraC235TestBar(99.5, 106, 98, 105, 21000))
	return bars
}

func kraC235TestDecision(t *testing.T, d *domain.Decision, side domain.Side) {
	t.Helper()
	if d == nil {
		t.Fatalf("expected decision, got nil")
	}
	if d.Kind != domain.DecisionEnter || d.Side != side || d.Instrument != "TEST" {
		t.Fatalf("unexpected decision: %+v", d)
	}
	if d.RiskUSDT != 0 || d.Confidence != 1.0 || d.Reason == "" {
		t.Fatalf("unexpected risk/confidence/reason: %+v", d)
	}
}

func TestKRA549KRAClassicC235OutsideBarTopLayerLong(t *testing.T) {
	d := (&KRAClassicC235{}).Evaluate(kraC235TestLongFixture(), "TEST")
	kraC235TestDecision(t, d, domain.Long)
}

func TestKRA549KRAClassicC235OutsideBarTopLayerShort(t *testing.T) {
	bars := kraC235TestBase(20, 101, 99)
	bars = append(bars, kraC235TestBar(100.5, 106, 94, 95, 21000))
	d := (&KRAClassicC235{}).Evaluate(bars, "TEST")
	kraC235TestDecision(t, d, domain.Short)
}

func TestKRA549KRAClassicC235LowerAmplitudeLayersNoDecision(t *testing.T) {
	low := make([]domain.Bar, 0, 21)
	for i := 0; i < 19; i++ {
		low = append(low, kraC235TestBar(100, 150, 50, 100, int64(i+1)*1000))
	}
	low = append(low, kraC235TestBar(100, 101, 99, 100, 20000))
	low = append(low, kraC235TestBar(100, 102, 98, 101.5, 21000))

	mid := make([]domain.Bar, 0, 21)
	for i := 0; i < 10; i++ {
		mid = append(mid, kraC235TestBar(100, 105, 95, 100, int64(i+1)*1000))
	}
	for i := 10; i < 20; i++ {
		mid = append(mid, kraC235TestBar(100, 101, 99, 100, int64(i+1)*1000))
	}
	mid = append(mid, kraC235TestBar(99, 104, 98, 103, 21000))

	c := &KRAClassicC235{}
	if d := c.Evaluate(low, "TEST"); d != nil {
		t.Fatalf("expected nil for lowest amplitude layer, got %+v", d)
	}
	if d := c.Evaluate(mid, "TEST"); d != nil {
		t.Fatalf("expected nil for middle amplitude layer, got %+v", d)
	}
}

func TestKRA549KRAClassicC235NonOutsideAndFlatCloseNoDecision(t *testing.T) {
	notOutside := kraC235TestBase(20, 101, 99)
	notOutside = append(notOutside, kraC235TestBar(99.5, 101, 98, 100, 21000))

	flat := kraC235TestBase(20, 101, 99)
	flat = append(flat, kraC235TestBar(100, 106, 98, 100, 21000))

	c := &KRAClassicC235{}
	if d := c.Evaluate(notOutside, "TEST"); d != nil {
		t.Fatalf("expected nil for non-outside bar, got %+v", d)
	}
	if d := c.Evaluate(flat, "TEST"); d != nil {
		t.Fatalf("expected nil for flat close, got %+v", d)
	}
}

func TestKRA549KRAClassicC235InsufficientAndInvalidBars(t *testing.T) {
	c := &KRAClassicC235{}
	if d := c.Evaluate(kraC235TestLongFixture()[:20], "TEST"); d != nil {
		t.Fatalf("expected nil for insufficient bars, got %+v", d)
	}
	cases := []struct {
		name   string
		mutate func([]domain.Bar) []domain.Bar
	}{
		{"nan close", func(b []domain.Bar) []domain.Bar { b[len(b)-1].Close = math.NaN(); return b }},
		{"inf high", func(b []domain.Bar) []domain.Bar { b[len(b)-1].High = math.Inf(1); return b }},
		{"high below low", func(b []domain.Bar) []domain.Bar { b[0].High = 90; b[0].Low = 95; return b }},
		{"close above high", func(b []domain.Bar) []domain.Bar { b[len(b)-1].High = 100; return b }},
		{"nonpositive price", func(b []domain.Bar) []domain.Bar { b[len(b)-1].Close = 0; return b }},
		{"negative volume", func(b []domain.Bar) []domain.Bar { b[0].Volume = -1; return b }},
		{"duplicate close time", func(b []domain.Bar) []domain.Bar { b[len(b)-1].CloseTime = b[len(b)-2].CloseTime; return b }},
		{"time goes backwards", func(b []domain.Bar) []domain.Bar { b[len(b)-1].CloseTime = 1; return b }},
		{"mixed zero time", func(b []domain.Bar) []domain.Bar { b[0].CloseTime = 0; return b }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := tc.mutate(kraC235TestLongFixture())
			if d := c.Evaluate(bars, "TEST"); d != nil {
				t.Fatalf("expected nil, got %+v", d)
			}
		})
	}
}

func TestKRA549KRAClassicC235UntimedFixture(t *testing.T) {
	bars := kraC235TestLongFixture()
	for i := range bars {
		bars[i].CloseTime = 0
	}
	d := (&KRAClassicC235{}).Evaluate(bars, "TEST")
	kraC235TestDecision(t, d, domain.Long)
}

func TestKRA549KRAClassicC235DeterministicAndInputUnchanged(t *testing.T) {
	bars := kraC235TestLongFixture()
	before := append([]domain.Bar(nil), bars...)
	c := &KRAClassicC235{}
	first := c.Evaluate(bars, "TEST")
	second := c.Evaluate(bars, "TEST")
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("non-deterministic result: %+v vs %+v", first, second)
	}
	if !reflect.DeepEqual(bars, before) {
		t.Fatalf("input bars were modified")
	}
}
