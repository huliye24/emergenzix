package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func kraC227TestBars(closes []float64) []domain.Bar {
	bars := make([]domain.Bar, len(closes))
	for i, closePrice := range closes {
		open := closePrice
		if i > 0 {
			open = closes[i-1]
		}
		high := math.Max(open, closePrice) + 0.5
		low := math.Min(open, closePrice) - 0.5
		if low <= 0 {
			low = math.Min(open, closePrice) * 0.5
		}
		bars[i] = domain.Bar{
			Open:      open,
			High:      high,
			Low:       low,
			Close:     closePrice,
			Volume:    1,
			CloseTime: int64(i+1) * 1000,
		}
	}
	return bars
}

func kraC227TestUptrend() []domain.Bar {
	closes := make([]float64, 60)
	for i := range closes {
		closes[i] = 100 + float64(i)
	}
	return kraC227TestBars(closes)
}

func kraC227TestLongBear() []domain.Bar {
	closes := make([]float64, 0, 100)
	for i := 0; i < 40; i++ {
		closes = append(closes, 200)
	}
	for i := 0; i < 60; i++ {
		closes = append(closes, 199-float64(i))
	}
	return kraC227TestBars(closes)
}

func kraC227TestCrashBase() []float64 {
	closes := make([]float64, 0, 60)
	for i := 0; i < 30; i++ {
		closes = append(closes, 100)
	}
	for i := 0; i < 10; i++ {
		closes = append(closes, 97-float64(3*i))
	}
	return closes
}

func kraC227TestCrashBottom() []domain.Bar {
	closes := make([]float64, 0, 60)
	for i := 0; i < 50; i++ {
		closes = append(closes, 100)
	}
	for i := 0; i < 10; i++ {
		closes = append(closes, 97-float64(3*i))
	}
	return kraC227TestBars(closes)
}

func kraC227TestCrashReboundVeto() []domain.Bar {
	closes := kraC227TestCrashBase()
	for i := 0; i < 20; i++ {
		closes = append(closes, 70+0.495*float64(i+1))
	}
	return kraC227TestBars(closes)
}

func kraC227TestCrashRecovery() []domain.Bar {
	closes := kraC227TestCrashBase()
	for i := 0; i < 20; i++ {
		closes = append(closes, 70+0.75*float64(i+1))
	}
	return kraC227TestBars(closes)
}

func kraC227TestSustainedDecline(steps int) []domain.Bar {
	closes := make([]float64, 0, 60)
	for i := 0; i < 60-steps; i++ {
		closes = append(closes, 100)
	}
	for i := 1; i <= steps; i++ {
		closes = append(closes, 100-0.1*float64(i))
	}
	return kraC227TestBars(closes)
}

func kraC227TestCollapse() []domain.Bar {
	closes := make([]float64, 0, 60)
	for i := 0; i < 50; i++ {
		closes = append(closes, 100)
	}
	for i := 1; i <= 10; i++ {
		closes = append(closes, 100-9.5*float64(i))
	}
	return kraC227TestBars(closes)
}

func kraC227TestExit(t *testing.T, d *domain.Decision, reason string) {
	t.Helper()
	if d == nil {
		t.Fatalf("expected decision, got nil")
	}
	if d.Kind != domain.DecisionExit || d.Side != domain.Long || d.Instrument != "TEST" {
		t.Fatalf("unexpected decision: %+v", d)
	}
	if d.RiskUSDT != 0 || d.Confidence != 1.0 || d.Reason != reason {
		t.Fatalf("unexpected risk/confidence/reason: %+v", d)
	}
}

func TestKRA538KRAClassicC227HealthyUptrendLong(t *testing.T) {
	d := (&KRAClassicC227{}).Evaluate(kraC227TestUptrend(), "TEST")
	if d == nil {
		t.Fatal("expected decision, got nil")
	}
	if d.Kind != domain.DecisionEnter || d.Side != domain.Long || d.Instrument != "TEST" {
		t.Fatalf("unexpected decision: %+v", d)
	}
	if d.RiskUSDT != 0 || d.Confidence != 1.0 || d.Reason != "C227 CapitalSurvivalEntry" {
		t.Fatalf("unexpected risk/confidence/reason: %+v", d)
	}
}

func TestKRA538KRAClassicC227LongBearReplayExitsNeverLong(t *testing.T) {
	bars := kraC227TestLongBear()
	c := &KRAClassicC227{}
	for end := 60; end <= len(bars); end++ {
		d := c.Evaluate(bars[:end], "TEST")
		if d == nil || d.Kind != domain.DecisionExit || d.Side != domain.Long {
			t.Fatalf("window end=%d expected defensive exit, got %+v", end, d)
		}
	}
}

func TestKRA538KRAClassicC227CrashBottomAndReboundVeto(t *testing.T) {
	c := &KRAClassicC227{}
	kraC227TestExit(t, c.Evaluate(kraC227TestCrashBottom(), "TEST"), "C227 CapitalSurvivalStop")

	veto := kraC227TestCrashReboundVeto()
	peak := kraC227PeakClose(veto, kraC227Lookback)
	drawdown := (peak - veto[len(veto)-1].Close) / peak
	if drawdown < kraC227CrashDrawdown || drawdown >= kraC227MaxDrawdown {
		t.Fatalf("fixture drawdown out of crash zone: %v", drawdown)
	}
	if !kraC227TrendUp(veto, len(veto)) {
		t.Fatal("fixture should have repaired short-term trend")
	}
	if d := c.Evaluate(veto, "TEST"); d != nil {
		t.Fatalf("expected nil for crash-zone rebound, got %+v", d)
	}
}

func TestKRA538KRAClassicC227RecoveryAfterCrashLong(t *testing.T) {
	c := &KRAClassicC227{}
	recovery := kraC227TestCrashRecovery()
	peak := kraC227PeakClose(recovery, kraC227Lookback)
	drawdown := (peak - recovery[len(recovery)-1].Close) / peak
	if drawdown >= kraC227CrashDrawdown {
		t.Fatalf("fixture should be below crash zone: %v", drawdown)
	}
	d := c.Evaluate(recovery, "TEST")
	if d == nil {
		t.Fatal("expected recovery long decision, got nil")
	}
	if d.Kind != domain.DecisionEnter || d.Side != domain.Long || d.Reason != "C227 CapitalSurvivalEntry" {
		t.Fatalf("unexpected recovery decision: %+v", d)
	}
}

func TestKRA538KRAClassicC227SustainedDeclineAndBoundary(t *testing.T) {
	c := &KRAClassicC227{}
	kraC227TestExit(t, c.Evaluate(kraC227TestSustainedDecline(10), "TEST"), "C227 CapitalSurvivalDecline")
	if d := c.Evaluate(kraC227TestSustainedDecline(9), "TEST"); d != nil {
		t.Fatalf("expected nil below decline threshold, got %+v", d)
	}
}

func TestKRA538KRAClassicC227CollapseAndDelistingUnknown(t *testing.T) {
	c := &KRAClassicC227{}
	kraC227TestExit(t, c.Evaluate(kraC227TestCollapse(), "TEST"), "C227 CapitalSurvivalCollapse")

	for _, bad := range []float64{0, math.NaN(), math.Inf(-1)} {
		bars := kraC227TestCollapse()
		bars[len(bars)-1].Close = bad
		if d := c.Evaluate(bars, "TEST"); d != nil {
			t.Fatalf("expected nil for invalid delisting data %v, got %+v", bad, d)
		}
	}
}

func TestKRA538KRAClassicC227InsufficientAndInvalidBars(t *testing.T) {
	c := &KRAClassicC227{}
	if d := c.Evaluate(kraC227TestUptrend()[:59], "TEST"); d != nil {
		t.Fatalf("expected nil for insufficient bars, got %+v", d)
	}
	cases := []struct {
		name   string
		mutate func([]domain.Bar) []domain.Bar
	}{
		{"nan close", func(b []domain.Bar) []domain.Bar { b[len(b)-1].Close = math.NaN(); return b }},
		{"inf high", func(b []domain.Bar) []domain.Bar { b[len(b)-1].High = math.Inf(1); return b }},
		{"high below low", func(b []domain.Bar) []domain.Bar { b[0].High = 90; b[0].Low = 95; return b }},
		{"close above high", func(b []domain.Bar) []domain.Bar { b[len(b)-1].High = 90; return b }},
		{"nonpositive price", func(b []domain.Bar) []domain.Bar { b[0].Close = 0; return b }},
		{"negative volume", func(b []domain.Bar) []domain.Bar { b[0].Volume = -1; return b }},
		{"duplicate close time", func(b []domain.Bar) []domain.Bar { b[len(b)-1].CloseTime = b[len(b)-2].CloseTime; return b }},
		{"time goes backwards", func(b []domain.Bar) []domain.Bar { b[len(b)-1].CloseTime = 1; return b }},
		{"mixed zero time", func(b []domain.Bar) []domain.Bar { b[0].CloseTime = 0; return b }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := tc.mutate(kraC227TestUptrend())
			if d := c.Evaluate(bars, "TEST"); d != nil {
				t.Fatalf("expected nil, got %+v", d)
			}
		})
	}
}

func TestKRA538KRAClassicC227UntimedFixture(t *testing.T) {
	bars := kraC227TestUptrend()
	for i := range bars {
		bars[i].CloseTime = 0
	}
	d := (&KRAClassicC227{}).Evaluate(bars, "TEST")
	if d == nil || d.Kind != domain.DecisionEnter || d.Side != domain.Long {
		t.Fatalf("expected long decision for untimed fixture, got %+v", d)
	}
}

func TestKRA538KRAClassicC227DeterministicAndInputUnchanged(t *testing.T) {
	bars := kraC227TestCrashRecovery()
	before := append([]domain.Bar(nil), bars...)
	c := &KRAClassicC227{}
	first := c.Evaluate(bars, "TEST")
	second := c.Evaluate(bars, "TEST")
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("non-deterministic result: %+v vs %+v", first, second)
	}
	if !reflect.DeepEqual(bars, before) {
		t.Fatalf("input bars were modified")
	}
}
