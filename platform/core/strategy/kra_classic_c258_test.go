package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func kraC258TestBar(t int64, open, high, low, close, volume float64) domain.Bar {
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

// kraC258TestUptrend has a four-bar impulse from 100 to 108 on average volume
// 100, then a two-bar pullback to 106 and 104 on average volume 45.
func kraC258TestUptrend() []domain.Bar {
	return []domain.Bar{
		kraC258TestBar(1_000, 100, 103, 99, 102, 100),
		kraC258TestBar(2_000, 102, 105, 101, 104, 100),
		kraC258TestBar(3_000, 104, 107, 103, 106, 100),
		kraC258TestBar(4_000, 106, 109, 105, 108, 100),
		kraC258TestBar(5_000, 108, 109, 105, 106, 50),
		kraC258TestBar(6_000, 106, 107, 103, 104, 40),
	}
}

// kraC258TestDowntrend is the mirror: impulse from 108 to 100, then a two-bar
// bounce to 102 and 104 on contracting volume.
func kraC258TestDowntrend() []domain.Bar {
	return []domain.Bar{
		kraC258TestBar(1_000, 108, 109, 105, 106, 100),
		kraC258TestBar(2_000, 106, 107, 103, 104, 100),
		kraC258TestBar(3_000, 104, 105, 101, 102, 100),
		kraC258TestBar(4_000, 102, 103, 99, 100, 100),
		kraC258TestBar(5_000, 100, 103, 99, 102, 50),
		kraC258TestBar(6_000, 102, 105, 101, 104, 40),
	}
}

func TestKRA570KRAClassicC258UptrendPullbackContractionReturnsLong(t *testing.T) {
	decision := (&KRAClassicC258{}).Evaluate(kraC258TestUptrend(), "TESTUSDT")
	if decision == nil {
		t.Fatal("expected a long continuation decision, got nil")
	}
	if decision.Kind != domain.DecisionEnter || decision.Side != domain.Long {
		t.Fatalf("got kind=%s side=%s, want enter/long", decision.Kind, decision.Side)
	}
	if decision.Instrument != "TESTUSDT" || decision.RiskUSDT != 0 {
		t.Fatalf("instrument=%q risk=%v", decision.Instrument, decision.RiskUSDT)
	}
	if !(decision.Confidence > 0 && decision.Confidence <= 1) {
		t.Fatalf("confidence = %v, want(0,1]", decision.Confidence)
	}
	if decision.Reason != "C258 PullbackVolumeContraction" {
		t.Fatalf("reason = %q", decision.Reason)
	}
}

func TestKRA570KRAClassicC258DowntrendPullbackContractionReturnsShort(t *testing.T) {
	decision := (&KRAClassicC258{}).Evaluate(kraC258TestDowntrend(), "TESTUSDT")
	if decision == nil {
		t.Fatal("expected a short continuation decision, got nil")
	}
	if decision.Kind != domain.DecisionEnter || decision.Side != domain.Short {
		t.Fatalf("got kind=%s side=%s, want enter/short", decision.Kind, decision.Side)
	}
	if decision.RiskUSDT != 0 {
		t.Fatalf("risk = %v, want 0", decision.RiskUSDT)
	}
}

func TestKRA570KRAClassicC258ExpandingPullbackVolumeReturnsNil(t *testing.T) {
	bars := kraC258TestUptrend()
	bars[4].Volume = 120
	bars[5].Volume = 130
	if got := (&KRAClassicC258{}).Evaluate(bars, "TESTUSDT"); got != nil {
		t.Fatalf("expected nil for expanding pullback volume, got %+v", got)
	}
}

func TestKRA570KRAClassicC258VolumeThresholdBoundary(t *testing.T) {
	// Pullback average exactly 80% of impulse average must still qualify.
	bars := kraC258TestUptrend()
	bars[4].Volume = 80
	bars[5].Volume = 80
	if got := (&KRAClassicC258{}).Evaluate(bars, "TESTUSDT"); got == nil {
		t.Fatal("expected decision at the 0.8 volume-ratio boundary")
	}
	bars[4].Volume = 80.001
	bars[5].Volume = 80.001
	if got := (&KRAClassicC258{}).Evaluate(bars, "TESTUSDT"); got != nil {
		t.Fatalf("expected nil just above the boundary, got %+v", got)
	}
}

func TestKRA570KRAClassicC258PullbackStructureRequired(t *testing.T) {
	// Pullback erases the whole impulse: closes back at the impulse start.
	bars := kraC258TestUptrend()
	bars[5].Close = 100
	bars[5].Low = 99
	if got := (&KRAClassicC258{}).Evaluate(bars, "TESTUSDT"); got != nil {
		t.Fatalf("expected nil when pullback breaks the trend, got %+v", got)
	}
	// No net impulse direction.
	flat := kraC258TestUptrend()
	flat[3].Open, flat[3].High, flat[3].Low, flat[3].Close = 100, 104, 99, 100
	if got := (&KRAClassicC258{}).Evaluate(flat, "TESTUSDT"); got != nil {
		t.Fatalf("expected nil without a directional impulse, got %+v", got)
	}
	// Pullback continues upward instead of retracing.
	rising := kraC258TestUptrend()
	rising[4].High, rising[4].Low, rising[4].Close = 111, 107, 110
	rising[5].Open, rising[5].High, rising[5].Low, rising[5].Close = 110, 113, 109, 112
	if got := (&KRAClassicC258{}).Evaluate(rising, "TESTUSDT"); got != nil {
		t.Fatalf("expected nil for non-retracing bars, got %+v", got)
	}
}

func TestKRA570KRAClassicC258InsufficientBarsReturnNil(t *testing.T) {
	strategy := &KRAClassicC258{}
	full := kraC258TestUptrend()
	for _, bars := range [][]domain.Bar{nil, {}, full[:1], full[:4]} {
		if got := strategy.Evaluate(bars, "TESTUSDT"); got != nil {
			t.Fatalf("expected nil for %d bars, got %+v", len(bars), got)
		}
	}
	if got := strategy.Evaluate(full, ""); got != nil {
		t.Fatalf("expected nil for empty instrument, got %+v", got)
	}
}

func TestKRA570KRAClassicC258MissingLiquidityReturnsNil(t *testing.T) {
	bars := kraC258TestUptrend()
	bars[5].Volume = 0
	if got := (&KRAClassicC258{}).Evaluate(bars, "TESTUSDT"); got != nil {
		t.Fatalf("expected nil for zero-volume bar, got %+v", got)
	}
}

func TestKRA570KRAClassicC258InvalidEvidenceReturnsNil(t *testing.T) {
	cases := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{"nan volume", func(b []domain.Bar) { b[2].Volume = math.NaN() }},
		{"inf close", func(b []domain.Bar) { b[3].Close = math.Inf(1) }},
		{"high below low", func(b []domain.Bar) { b[1].High = 90 }},
		{"non-positive low", func(b []domain.Bar) { b[0].Low = 0 }},
		{"reversed times", func(b []domain.Bar) { b[4].OpenTime = b[4].CloseTime }},
		{"unsorted times", func(b []domain.Bar) { b[5].CloseTime = b[4].CloseTime }},
		{"instrument mismatch", func(b []domain.Bar) { b[4].Instrument = "OTHERUSDT" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := kraC258TestUptrend()
			tc.mutate(bars)
			if got := (&KRAClassicC258{}).Evaluate(bars, "TESTUSDT"); got != nil {
				t.Fatalf("expected nil, got %+v", got)
			}
		})
	}
}

func TestKRA570KRAClassicC258DeterministicAndInputUnchanged(t *testing.T) {
	bars := kraC258TestUptrend()
	original := append([]domain.Bar(nil), bars...)
	strategy := &KRAClassicC258{}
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
