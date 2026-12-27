package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func KRAC138kraC138TestBars(opens, closes []float64) []domain.Bar {
	bars := make([]domain.Bar, len(closes))
	for i := range closes {
		open := closes[i]
		if opens != nil {
			open = opens[i]
		}
		high := math.Max(open, closes[i]) * 1.001
		low := math.Min(open, closes[i]) * 0.999
		bars[i] = domain.Bar{
			Instrument: "TEST",
			Interval:   "1m",
			OpenTime:   int64(i) * 60000,
			CloseTime:  int64(i+1)*60000 - 1,
			Open:       open,
			High:       high,
			Low:        low,
			Close:      closes[i],
			Volume:     1,
		}
	}
	return bars
}

func KRAC138kraC138Near(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestKRAC138KRAClassicC138EvaluateBoundaryAccepted(t *testing.T) {
	bars := KRAC138kraC138TestBars([]float64{99, 100, 100, 100, 100}, []float64{100, 100, 100, 100, 100})
	d := (&KRAC138KRAClassicC138{}).Evaluate(bars, "TEST")
	if d == nil {
		t.Fatal("expected decision at leverage exactly 3.0x")
	}
	if d.Kind != domain.DecisionWait || d.Side != domain.Flat || d.Instrument != "TEST" {
		t.Fatalf("unexpected neutral diagnostic: %+v", d)
	}
	if d.RiskUSDT != 0 || d.Confidence <= 0 || d.Confidence > 1 || d.Reason == "" || len(d.Evidence) == 0 {
		t.Fatalf("missing confidence/reason/evidence: %+v", d)
	}

	res, ok := KRAC138kraC138Simulate(bars)
	if !ok || res.Rejected || res.Expansions != 1 {
		t.Fatalf("unexpected simulation state: ok=%v %+v", ok, res)
	}
	if !KRAC138kraC138Near(res.PreLeverage, 2.0, 1e-12) || !KRAC138kraC138Near(res.PostLeverage, 3.0, 1e-12) {
		t.Fatalf("expected pre=2.0 post=3.0, got %+v", res)
	}
}

func TestKRAC138KRAClassicC138EvaluateRejectsAboveCeiling(t *testing.T) {
	// Two flat-price expansions: the second candidate would be 4.5x.
	bars := KRAC138kraC138TestBars([]float64{99, 100, 100, 100, 100, 100, 100, 100, 100},
		[]float64{100, 100, 100, 100, 100, 100, 100, 100, 100})
	if d := (&KRAC138KRAClassicC138{}).Evaluate(bars, "TEST"); d != nil {
		t.Fatalf("expected rejection of 4.5x candidate, got %+v", d)
	}
	res, ok := KRAC138kraC138Simulate(bars)
	if !ok || !res.Rejected || res.RejectedAt != 8 {
		t.Fatalf("expected rejection at bar 8, got ok=%v %+v", ok, res)
	}

	// Pre-expansion leverage 2.667x, post-expansion 4.0x.
	drop := KRAC138kraC138TestBars([]float64{99, 95, 90, 85, 80}, []float64{100, 95, 90, 85, 80})
	if d := (&KRAC138KRAClassicC138{}).Evaluate(drop, "TEST"); d != nil {
		t.Fatalf("expected rejection of post-expansion 4.0x, got %+v", d)
	}
	res, ok = KRAC138kraC138Simulate(drop)
	if !ok || !res.Rejected || res.RejectedAt != 4 || !KRAC138kraC138Near(res.PostLeverage, 4.0, 1e-12) {
		t.Fatalf("unexpected post-expansion rejection: ok=%v %+v", ok, res)
	}

	// Existing position alone already exceeds 3.0x at bar 4.
	preOver := KRAC138kraC138TestBars([]float64{99, 94, 88, 82, 74}, []float64{100, 94, 88, 82, 74})
	if d := (&KRAC138KRAClassicC138{}).Evaluate(preOver, "TEST"); d != nil {
		t.Fatalf("expected rejection when pre-expansion leverage exceeds 3.0x, got %+v", d)
	}
	res, ok = KRAC138kraC138Simulate(preOver)
	if !ok || !res.Rejected || res.RejectedAt != 4 || res.PreLeverage <= 3.0 {
		t.Fatalf("unexpected pre-expansion rejection: ok=%v %+v", ok, res)
	}
}

func TestKRAC138KRAClassicC138EvaluateLongAndShort(t *testing.T) {
	longBars := KRAC138kraC138TestBars([]float64{99, 102, 104, 106, 108}, []float64{100, 102, 104, 106, 108})
	d := (&KRAC138KRAClassicC138{}).Evaluate(longBars, "TEST")
	if d == nil {
		t.Fatal("expected long expansion sequence to pass")
	}
	res, ok := KRAC138kraC138Simulate(longBars)
	if !ok || res.Side != domain.Long || res.Expansions != 1 || res.PostLeverage <= res.PreLeverage {
		t.Fatalf("unexpected long simulation: ok=%v %+v", ok, res)
	}
	if res.PostLeverage > KRAC138kraC138MaxLeverage {
		t.Fatalf("long post leverage exceeds ceiling: %+v", res)
	}

	shortBars := KRAC138kraC138TestBars([]float64{101, 100, 98, 96, 94, 92}, []float64{100, 98, 96, 94, 92})
	d = (&KRAC138KRAClassicC138{}).Evaluate(shortBars, "TEST")
	if d == nil {
		t.Fatal("expected short expansion sequence to pass")
	}
	res, ok = KRAC138kraC138Simulate(shortBars)
	if !ok || res.Side != domain.Short || res.Expansions != 1 || res.PostLeverage <= res.PreLeverage {
		t.Fatalf("unexpected short simulation: ok=%v %+v", ok, res)
	}
}

func TestKRAC138KRAClassicC138EvaluateInvalidEvidence(t *testing.T) {
	if d := (&KRAC138KRAClassicC138{}).Evaluate(KRAC138kraC138TestBars(nil, []float64{100, 100, 100, 100}), "TEST"); d != nil {
		t.Fatalf("expected nil for insufficient bars, got %+v", d)
	}
	flat := KRAC138kraC138TestBars(nil, []float64{100, 100, 100, 100, 100})
	if d := (&KRAC138KRAClassicC138{}).Evaluate(flat, "TEST"); d != nil {
		t.Fatalf("expected nil for flat first bar, got %+v", d)
	}

	badNaN := KRAC138kraC138TestBars([]float64{99, 100, 100, 100, 100}, []float64{100, 100, 100, 100, 100})
	badNaN[2].Close = math.NaN()
	if d := (&KRAC138KRAClassicC138{}).Evaluate(badNaN, "TEST"); d != nil {
		t.Fatalf("expected nil for NaN close, got %+v", d)
	}

	badRange := KRAC138kraC138TestBars([]float64{99, 100, 100, 100, 100}, []float64{100, 100, 100, 100, 100})
	badRange[1].High = badRange[1].Low - 1
	if d := (&KRAC138KRAClassicC138{}).Evaluate(badRange, "TEST"); d != nil {
		t.Fatalf("expected nil for high < low, got %+v", d)
	}

	badTime := KRAC138kraC138TestBars([]float64{99, 100, 100, 100, 100}, []float64{100, 100, 100, 100, 100})
	badTime[2].CloseTime = badTime[1].CloseTime
	if d := (&KRAC138KRAClassicC138{}).Evaluate(badTime, "TEST"); d != nil {
		t.Fatalf("expected nil for non-increasing times, got %+v", d)
	}

	badVolume := KRAC138kraC138TestBars([]float64{99, 100, 100, 100, 100}, []float64{100, 100, 100, 100, 100})
	badVolume[1].Volume = -1
	if d := (&KRAC138KRAClassicC138{}).Evaluate(badVolume, "TEST"); d != nil {
		t.Fatalf("expected nil for negative volume, got %+v", d)
	}
}

func TestKRAC138KRAClassicC138EvaluateDeterministicAndPure(t *testing.T) {
	bars := KRAC138kraC138TestBars([]float64{99, 102, 104, 106, 108}, []float64{100, 102, 104, 106, 108})
	before := append([]domain.Bar(nil), bars...)
	c := &KRAC138KRAClassicC138{}
	d1 := c.Evaluate(bars, "TEST")
	d2 := c.Evaluate(bars, "TEST")
	if !reflect.DeepEqual(bars, before) {
		t.Fatal("Evaluate modified its input")
	}
	if d1 == nil || d2 == nil || !reflect.DeepEqual(d1, d2) {
		t.Fatalf("Evaluate is not deterministic: %+v vs %+v", d1, d2)
	}
}
