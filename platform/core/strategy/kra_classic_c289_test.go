package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const kraC289TestDay = int64(1_704_067_200_000) // 2024-01-01T00:00:00Z

func kraC289TestBar(openTime int64, open, high, low, close, volume float64) domain.Bar {
	return domain.Bar{
		Instrument: "TEST",
		Interval:   "1h",
		OpenTime:   openTime,
		CloseTime:  openTime + int64(3_600_000),
		Open:       open,
		High:       high,
		Low:        low,
		Close:      close,
		Volume:     volume,
	}
}

func kraC289TestContinuation() []domain.Bar {
	return []domain.Bar{
		kraC289TestBar(kraC289TestDay, 100, 102, 99, 101, 1),
		kraC289TestBar(kraC289TestDay+3_600_000, 101, 104, 100, 103, 1),
		kraC289TestBar(kraC289TestDay+7_200_000, 103, 107, 102, 106, 1),
	}
}

func TestKRA602KRAClassicC289Continuation(t *testing.T) {
	c := &KRAClassicC289{}
	got := c.Evaluate(kraC289TestContinuation(), "TEST")
	if got == nil {
		t.Fatal("expected continuation decision")
	}
	if got.Kind != domain.DecisionEnter || got.Side != domain.Long {
		t.Fatalf("unexpected kind/side: %+v", got)
	}
	if got.Instrument != "TEST" || got.RiskUSDT != 0 {
		t.Fatalf("unexpected instrument/risk: %+v", got)
	}
	if got.Reason != "C289 SessionAnchorContinuation" || got.Confidence != 0.60 {
		t.Fatalf("unexpected reason/confidence: %+v", got)
	}
}

func TestKRA602KRAClassicC289Reversion(t *testing.T) {
	c := &KRAClassicC289{}
	t.Run("slowdown still above anchor", func(t *testing.T) {
		bars := []domain.Bar{
			kraC289TestBar(kraC289TestDay, 100, 103, 99, 102, 1),
			kraC289TestBar(kraC289TestDay+3_600_000, 102, 109, 101, 108, 1),
			kraC289TestBar(kraC289TestDay+7_200_000, 108, 109, 103, 104, 1),
		}
		got := c.Evaluate(bars, "TEST")
		if got == nil || got.Kind != domain.DecisionEnter || got.Side != domain.Short {
			t.Fatalf("expected short reversion, got %+v", got)
		}
		if got.Reason != "C289 SessionAnchorReversion" || got.Confidence != 0.55 {
			t.Fatalf("unexpected reason/confidence: %+v", got)
		}
	})
	t.Run("crossed anchor", func(t *testing.T) {
		bars := []domain.Bar{
			kraC289TestBar(kraC289TestDay, 100, 101, 99, 100.5, 1),
			kraC289TestBar(kraC289TestDay+3_600_000, 100.5, 101, 95, 96, 1),
			kraC289TestBar(kraC289TestDay+7_200_000, 96, 102, 95, 101, 1),
		}
		got := c.Evaluate(bars, "TEST")
		if got == nil || got.Side != domain.Long || got.Reason != "C289 SessionAnchorReversion" {
			t.Fatalf("expected long reversion after anchor cross, got %+v", got)
		}
	})
}

func TestKRA602KRAClassicC289SessionBoundary(t *testing.T) {
	c := &KRAClassicC289{}
	bars := []domain.Bar{
		kraC289TestBar(kraC289TestDay-3_600_000, 200, 201, 199, 200, 1),
		kraC289TestBar(kraC289TestDay, 100, 102, 99, 101, 1),
		kraC289TestBar(kraC289TestDay+3_600_000, 101, 103, 100, 102, 1),
		kraC289TestBar(kraC289TestDay+7_200_000, 102, 104, 101, 103, 1),
	}
	got := c.Evaluate(bars, "TEST")
	if got == nil || got.Side != domain.Long {
		t.Fatalf("expected long continuation from current session anchor, got %+v", got)
	}
	if got.Reason != "C289 SessionAnchorContinuation" || got.Confidence != 0.60 {
		t.Fatalf("anchor leaked from previous session: %+v", got)
	}
}

func TestKRA602KRAClassicC289FlatAndInsufficient(t *testing.T) {
	c := &KRAClassicC289{}
	if got := c.Evaluate(nil, "TEST"); got != nil {
		t.Fatalf("expected nil for empty bars, got %+v", got)
	}
	if got := c.Evaluate(kraC289TestContinuation()[:2], "TEST"); got != nil {
		t.Fatalf("expected nil for two bars, got %+v", got)
	}
	flat := []domain.Bar{
		kraC289TestBar(kraC289TestDay, 100, 100.5, 99.5, 100, 1),
		kraC289TestBar(kraC289TestDay+3_600_000, 100, 100.5, 99.5, 100, 1),
		kraC289TestBar(kraC289TestDay+7_200_000, 100, 100.5, 99.5, 100, 1),
	}
	if got := c.Evaluate(flat, "TEST"); got != nil {
		t.Fatalf("expected nil with zero displacement, got %+v", got)
	}
	// New session has only two bars even though the slice has three.
	shortSession := []domain.Bar{
		kraC289TestBar(kraC289TestDay-3_600_000, 100, 102, 99, 101, 1),
		kraC289TestBar(kraC289TestDay, 101, 103, 100, 102, 1),
		kraC289TestBar(kraC289TestDay+3_600_000, 102, 104, 101, 103, 1),
	}
	if got := c.Evaluate(shortSession, "TEST"); got != nil {
		t.Fatalf("expected nil when current session is too short, got %+v", got)
	}
}

func TestKRA602KRAClassicC289InvalidBars(t *testing.T) {
	c := &KRAClassicC289{}
	cases := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{"nan close", func(b []domain.Bar) { b[2].Close = math.NaN() }},
		{"inf high", func(b []domain.Bar) { b[2].High = math.Inf(1) }},
		{"high below low", func(b []domain.Bar) { b[1].High = b[1].Low - 1 }},
		{"negative volume", func(b []domain.Bar) { b[1].Volume = -1 }},
		{"non-positive price", func(b []domain.Bar) { b[1].Open = 0 }},
		{"overlapping times", func(b []domain.Bar) { b[2].OpenTime = b[1].OpenTime }},
		{"duplicate close time", func(b []domain.Bar) { b[2].CloseTime = b[1].CloseTime }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := kraC289TestContinuation()
			tc.mutate(bars)
			if got := c.Evaluate(bars, "TEST"); got != nil {
				t.Fatalf("expected nil for invalid bars, got %+v", got)
			}
		})
	}
}

func TestKRA602KRAClassicC289DeterministicAndInputStable(t *testing.T) {
	c := &KRAClassicC289{}
	bars := kraC289TestContinuation()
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
