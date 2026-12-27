package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func kraC259TestBar(t int64, open, high, low, close, volume float64) domain.Bar {
	return domain.Bar{
		Instrument: "TESTUSDT",
		Interval:   "1m",
		OpenTime:   t,
		CloseTime:  t + 60_000,
		Open:       open,
		High:       high,
		Low:        low,
		Close:      close,
		Volume:     volume,
	}
}

// kraC259TestUpside builds a base range of 99..110, an upside attempt that
// wicks to 115 but closes back at 108, then two lower closes at 104 and 98.
func kraC259TestUpside() []domain.Bar {
	return []domain.Bar{
		kraC259TestBar(1_000, 100, 106, 99, 105, 10),
		kraC259TestBar(2_000, 105, 110, 104, 108, 10),
		kraC259TestBar(3_000, 108, 109, 101, 102, 10),
		kraC259TestBar(4_000, 102, 115, 101, 108, 12),
		kraC259TestBar(5_000, 108, 109, 103, 104, 11),
		kraC259TestBar(6_000, 104, 105, 97, 98, 11),
	}
}

// kraC259TestDownside is the mirror: a downward attempt to 95 closes back at
// 102, then two higher closes at 106 and 112.
func kraC259TestDownside() []domain.Bar {
	return []domain.Bar{
		kraC259TestBar(1_000, 100, 106, 99, 105, 10),
		kraC259TestBar(2_000, 105, 110, 104, 108, 10),
		kraC259TestBar(3_000, 108, 109, 101, 102, 10),
		kraC259TestBar(4_000, 102, 105, 95, 102, 12),
		kraC259TestBar(5_000, 102, 107, 101, 106, 11),
		kraC259TestBar(6_000, 106, 113, 105, 112, 11),
	}
}

func TestKRA571KRAClassicC259FailedUpsideBreakoutExitsLong(t *testing.T) {
	strategy := &KRAClassicC259{}
	decision := strategy.Evaluate(kraC259TestUpside(), "TESTUSDT")
	if decision == nil {
		t.Fatal("expected a failed-breakout exit decision, got nil")
	}
	if decision.Kind != domain.DecisionExit {
		t.Fatalf("kind = %s, want exit", decision.Kind)
	}
	if decision.Side != domain.Long {
		t.Fatalf("side = %s, want long(position being exited)", decision.Side)
	}
	if decision.Instrument != "TESTUSDT" {
		t.Fatalf("instrument = %q, want TESTUSDT", decision.Instrument)
	}
	if decision.RiskUSDT != 0 {
		t.Fatalf("risk = %v, want 0", decision.RiskUSDT)
	}
	if !(decision.Confidence > 0 && decision.Confidence <= 1) {
		t.Fatalf("confidence = %v, want(0,1]", decision.Confidence)
	}
	if decision.Reason != "C259 FailedBreakoutExit" {
		t.Fatalf("reason = %q", decision.Reason)
	}
}

func TestKRA571KRAClassicC259FailedDownsideBreakdownExitsShort(t *testing.T) {
	strategy := &KRAClassicC259{}
	decision := strategy.Evaluate(kraC259TestDownside(), "TESTUSDT")
	if decision == nil {
		t.Fatal("expected a failed-breakdown exit decision, got nil")
	}
	if decision.Kind != domain.DecisionExit || decision.Side != domain.Short {
		t.Fatalf("got kind=%s side=%s, want exit/short", decision.Kind, decision.Side)
	}
	if decision.RiskUSDT != 0 {
		t.Fatalf("risk = %v, want 0", decision.RiskUSDT)
	}
}

func TestKRA571KRAClassicC259HeldBreakoutReturnsNil(t *testing.T) {
	bars := kraC259TestUpside()
	bars[3].Close = 112 // closes above the 110 range high: breakout held
	if got := (&KRAClassicC259{}).Evaluate(bars, "TESTUSDT"); got != nil {
		t.Fatalf("expected nil for held breakout, got %+v", got)
	}
}

func TestKRA571KRAClassicC259NoContinuationReturnsNil(t *testing.T) {
	bars := kraC259TestUpside()
	bars[5].High = 107 // second failure bar closes higher than the first
	bars[5].Close = 106
	bars[5].Low = 103
	if got := (&KRAClassicC259{}).Evaluate(bars, "TESTUSDT"); got != nil {
		t.Fatalf("expected nil without continuous decline, got %+v", got)
	}
}

func TestKRA571KRAClassicC259InsufficientBarsReturnNil(t *testing.T) {
	strategy := &KRAClassicC259{}
	full := kraC259TestUpside()
	for _, bars := range [][]domain.Bar{nil, {}, full[:1], full[:4]} {
		if got := strategy.Evaluate(bars, "TESTUSDT"); got != nil {
			t.Fatalf("expected nil for %d bars, got %+v", len(bars), got)
		}
	}
	if got := strategy.Evaluate(full, ""); got != nil {
		t.Fatalf("expected nil for empty instrument, got %+v", got)
	}
}

func TestKRA571KRAClassicC259MissingLiquidityReturnsNil(t *testing.T) {
	bars := kraC259TestUpside()
	bars[5].Volume = 0 // missing liquidity -> UNKNOWN
	if got := (&KRAClassicC259{}).Evaluate(bars, "TESTUSDT"); got != nil {
		t.Fatalf("expected nil for zero-volume bar, got %+v", got)
	}
}

func TestKRA571KRAClassicC259InvalidEvidenceReturnsNil(t *testing.T) {
	cases := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{"nan close", func(b []domain.Bar) { b[2].Close = math.NaN() }},
		{"inf high", func(b []domain.Bar) { b[1].High = math.Inf(1) }},
		{"high below low", func(b []domain.Bar) { b[0].High = 90 }},
		{"non-positive price", func(b []domain.Bar) { b[0].Open = 0 }},
		{"reversed times", func(b []domain.Bar) { b[5].CloseTime = b[4].CloseTime }},
		{"open after close", func(b []domain.Bar) { b[2].OpenTime = b[2].CloseTime }},
		{"instrument mismatch", func(b []domain.Bar) { b[3].Instrument = "OTHERUSDT" }},
		{"zero-width range", func(b []domain.Bar) {
			for i := 0; i < 3; i++ {
				b[i].Open, b[i].High, b[i].Low, b[i].Close = 100, 100, 100, 100
			}
			b[3].Open, b[3].High, b[3].Low, b[3].Close = 100, 115, 97, 100
			b[4].Open, b[4].High, b[4].Low, b[4].Close = 100, 100, 95, 95
			b[5].Open, b[5].High, b[5].Low, b[5].Close = 95, 95, 90, 90
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := kraC259TestUpside()
			tc.mutate(bars)
			if got := (&KRAClassicC259{}).Evaluate(bars, "TESTUSDT"); got != nil {
				t.Fatalf("expected nil, got %+v", got)
			}
		})
	}
}

func TestKRA571KRAClassicC259DeterministicAndInputUnchanged(t *testing.T) {
	bars := kraC259TestUpside()
	original := append([]domain.Bar(nil), bars...)
	strategy := &KRAClassicC259{}
	first := strategy.Evaluate(bars, "TESTUSDT")
	second := strategy.Evaluate(bars, "TESTUSDT")
	if first == nil || second == nil {
		t.Fatal("expected decisions")
	}
	if !reflect.DeepEqual(*first, *second) {
		t.Fatalf("repeat run differed: %+v vs %+v", first, second)
	}
	for i := range bars {
		if bars[i] != original[i] {
			t.Fatalf("input bar %d was modified", i)
		}
	}
}
