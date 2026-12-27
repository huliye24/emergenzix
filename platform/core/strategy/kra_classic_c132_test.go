package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func KRAC132kraC132TestBarsFromReturns(returns []float64) []domain.Bar {
	closes := make([]float64, len(returns)+1)
	closes[0] = 100
	for i, ret := range returns {
		closes[i+1] = closes[i] * (1 + ret)
	}
	bars := make([]domain.Bar, len(closes))
	for i, close := range closes {
		bars[i] = domain.Bar{
			Instrument: "TEST",
			Interval:   "1m",
			OpenTime:   int64(i) * 60000,
			CloseTime:  int64(i+1)*60000 - 1,
			Open:       close,
			High:       close * 1.001,
			Low:        close * 0.999,
			Close:      close,
			Volume:     1,
		}
	}
	return bars
}

func KRAC132kraC132Near(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestKRAC132KRAClassicC132EvaluateCoveredByFewLargeWins(t *testing.T) {
	// Six net losses of 1.1% and two net wins of 9.9%: win rate 25%, payoff 9.
	returns := []float64{-0.01, -0.01, -0.01, -0.01, -0.01, -0.01, 0.10, 0.10}
	bars := KRAC132kraC132TestBarsFromReturns(returns)
	d := (&KRAC132KRAClassicC132{}).Evaluate(bars, "TEST")
	if d == nil {
		t.Fatal("expected low-win-rate/high-payoff diagnostic")
	}
	if d.Kind != domain.DecisionWait || d.Side != domain.Flat || d.Instrument != "TEST" {
		t.Fatalf("unexpected neutral diagnostic: %+v", d)
	}
	if d.RiskUSDT != 0 || d.Confidence <= 0 || d.Confidence > 1 || d.Reason == "" || len(d.Evidence) == 0 {
		t.Fatalf("missing confidence/reason/evidence: %+v", d)
	}
	m, ok := KRAC132kraC132Measure(bars)
	if !ok {
		t.Fatal("expected valid metrics")
	}
	if m.Trades != 8 || m.Wins != 2 || m.Losses != 6 || m.Scratches != 0 {
		t.Fatalf("unexpected counts: %+v", m)
	}
	if !KRAC132kraC132Near(m.WinRate, 0.25, 1e-12) || !KRAC132kraC132Near(m.Payoff, 9.0, 1e-9) {
		t.Fatalf("unexpected win rate/payoff: %+v", m)
	}
	if !KRAC132kraC132Near(m.Expectancy, 0.0165, 1e-9) || !KRAC132kraC132Near(m.ProfitFactor, 3.0, 1e-9) {
		t.Fatalf("unexpected expectancy/profit factor: %+v", m)
	}
	if m.MaxDrawdown <= 0 || !KRAC132kraC132Near(m.WorstTrade, -0.011, 1e-9) || !KRAC132kraC132Near(m.LowerTailMean, -0.011, 1e-9) {
		t.Fatalf("unexpected drawdown/tail: %+v", m)
	}
}

func TestKRAC132KRAClassicC132EvaluateRejectsHighWinRate(t *testing.T) {
	// Six +10% wins and four -1% losses: payoff ~9, profit factor > 1, but the
	// win rate is 60%, so it is not the low-win-rate hypothesis.
	returns := []float64{0.10, 0.10, -0.01, 0.10, -0.01, 0.10, -0.01, 0.10, -0.01, 0.10}
	bars := KRAC132kraC132TestBarsFromReturns(returns)
	if d := (&KRAC132KRAClassicC132{}).Evaluate(bars, "TEST"); d != nil {
		t.Fatalf("expected nil for high win rate, got %+v", d)
	}
	m, ok := KRAC132kraC132Measure(bars)
	if !ok || m.WinRate <= 0.5 || m.Payoff < KRAC132kraC132MinPayoff || m.Expectancy <= 0 {
		t.Fatalf("fixture should fail only the win-rate gate: ok=%v %+v", ok, m)
	}
}

func TestKRAC132KRAClassicC132EvaluateRejectsUncoveredLosses(t *testing.T) {
	// Two +3% wins cannot cover eight -1% losses on a post-cost basis.
	returns := []float64{0.03, -0.01, -0.01, -0.01, -0.01, 0.03, -0.01, -0.01, -0.01, -0.01}
	bars := KRAC132kraC132TestBarsFromReturns(returns)
	if d := (&KRAC132KRAClassicC132{}).Evaluate(bars, "TEST"); d != nil {
		t.Fatalf("expected nil when wins do not cover losses, got %+v", d)
	}
	m, ok := KRAC132kraC132Measure(bars)
	if !ok || m.WinRate >= 0.5 || m.Payoff < KRAC132kraC132MinPayoff || m.Expectancy >= 0 || m.ProfitFactor >= 1 {
		t.Fatalf("unexpected coverage metrics: ok=%v %+v", ok, m)
	}
}

func TestKRAC132KRAClassicC132CostFlipsExpectancy(t *testing.T) {
	// Gross wins (+1%) cover gross losses (-0.15% x 8), but the frozen 10 bps
	// round-trip cost turns post-cost expectancy negative.
	returns := []float64{0.01, -0.0015, -0.0015, -0.0015, -0.0015, 0.01, -0.0015, -0.0015, -0.0015, -0.0015}
	bars := KRAC132kraC132TestBarsFromReturns(returns)
	if d := (&KRAC132KRAClassicC132{}).Evaluate(bars, "TEST"); d != nil {
		t.Fatalf("expected nil after cost, got %+v", d)
	}
	m, ok := KRAC132kraC132Measure(bars)
	if !ok || m.WinRate >= 0.5 || m.Payoff < KRAC132kraC132MinPayoff || m.Expectancy >= 0 {
		t.Fatalf("fixture should fail only the post-cost expectation gate: ok=%v %+v", ok, m)
	}
}

func TestKRAC132KRAClassicC132EvaluateInvalidEvidence(t *testing.T) {
	if d := (&KRAC132KRAClassicC132{}).Evaluate(KRAC132kraC132TestBarsFromReturns([]float64{-0.01, -0.01, -0.01, -0.01, 0.1, 0.1, -0.01}), "TEST"); d != nil {
		t.Fatalf("expected nil for fewer than 8 trades, got %+v", d)
	}

	badNaN := KRAC132kraC132TestBarsFromReturns([]float64{-0.01, -0.01, -0.01, -0.01, -0.01, -0.01, 0.1, 0.1})
	badNaN[3].Close = math.NaN()
	if d := (&KRAC132KRAClassicC132{}).Evaluate(badNaN, "TEST"); d != nil {
		t.Fatalf("expected nil for NaN close, got %+v", d)
	}

	badRange := KRAC132kraC132TestBarsFromReturns([]float64{-0.01, -0.01, -0.01, -0.01, -0.01, -0.01, 0.1, 0.1})
	badRange[2].High = badRange[2].Low - 1
	if d := (&KRAC132KRAClassicC132{}).Evaluate(badRange, "TEST"); d != nil {
		t.Fatalf("expected nil for high < low, got %+v", d)
	}

	badTime := KRAC132kraC132TestBarsFromReturns([]float64{-0.01, -0.01, -0.01, -0.01, -0.01, -0.01, 0.1, 0.1})
	badTime[2].CloseTime = badTime[1].CloseTime
	if d := (&KRAC132KRAClassicC132{}).Evaluate(badTime, "TEST"); d != nil {
		t.Fatalf("expected nil for non-increasing times, got %+v", d)
	}

	badVolume := KRAC132kraC132TestBarsFromReturns([]float64{-0.01, -0.01, -0.01, -0.01, -0.01, -0.01, 0.1, 0.1})
	badVolume[1].Volume = -1
	if d := (&KRAC132KRAClassicC132{}).Evaluate(badVolume, "TEST"); d != nil {
		t.Fatalf("expected nil for negative volume, got %+v", d)
	}
}

func TestKRAC132KRAClassicC132EvaluateDeterministicAndPure(t *testing.T) {
	bars := KRAC132kraC132TestBarsFromReturns([]float64{-0.01, -0.01, -0.01, -0.01, -0.01, -0.01, 0.10, 0.10})
	before := append([]domain.Bar(nil), bars...)
	c := &KRAC132KRAClassicC132{}
	d1 := c.Evaluate(bars, "TEST")
	d2 := c.Evaluate(bars, "TEST")
	if !reflect.DeepEqual(bars, before) {
		t.Fatal("Evaluate modified its input")
	}
	if d1 == nil || d2 == nil || !reflect.DeepEqual(d1, d2) {
		t.Fatalf("Evaluate is not deterministic: %+v vs %+v", d1, d2)
	}
}
