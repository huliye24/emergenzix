package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func KRAC134kraC134TestBars(closes []float64) []domain.Bar {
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

func KRAC134kraC134Near(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestKRAC134KRAClassicC134EvaluateIsolatesProfit(t *testing.T) {
	bars := KRAC134kraC134TestBars([]float64{100, 102, 104, 106, 108, 110, 112, 114, 116})
	d := (&KRAC134KRAClassicC134{}).Evaluate(bars, "TEST")
	if d == nil {
		t.Fatal("expected periodic isolation diagnostic")
	}
	if d.Kind != domain.DecisionWait || d.Side != domain.Flat || d.Instrument != "TEST" {
		t.Fatalf("unexpected neutral diagnostic: %+v", d)
	}
	if d.RiskUSDT != 0 || d.Confidence <= 0 || d.Confidence > 1 || d.Reason == "" || len(d.Evidence) == 0 {
		t.Fatalf("missing confidence/reason/evidence: %+v", d)
	}
	res, ok := KRAC134kraC134Simulate(bars)
	if !ok || !res.Invariant || res.Sweeps != 2 {
		t.Fatalf("unexpected simulation state: ok=%v %+v", ok, res)
	}
	if !KRAC134kraC134Near(res.Isolated, 785.185185, 1e-5) || !KRAC134kraC134Near(res.Available, 10785.185185, 1e-5) {
		t.Fatalf("unexpected isolated/available split: %+v", res)
	}
}

func TestKRAC134KRAClassicC134IsolatedFundsNotReused(t *testing.T) {
	// After the first sweep at 108, price crashes to 1. If isolated funds were
	// reused as margin they would absorb the loss; they must stay isolated.
	bars := KRAC134kraC134TestBars([]float64{100, 102, 104, 106, 108, 1})
	d := (&KRAC134KRAClassicC134{}).Evaluate(bars, "TEST")
	if d == nil {
		t.Fatal("expected isolation diagnostic to survive the crash")
	}
	res, ok := KRAC134kraC134Simulate(bars)
	if !ok || !res.Invariant || res.Sweeps != 1 {
		t.Fatalf("unexpected simulation state: ok=%v %+v", ok, res)
	}
	if !KRAC134kraC134Near(res.Isolated, 400, 1e-9) {
		t.Fatalf("isolated funds changed during drawdown: %+v", res)
	}
	if !KRAC134kraC134Near(res.Available, 10400.0/108.0, 1e-6) {
		t.Fatalf("available margin did not absorb the full loss: %+v", res)
	}
	if !KRAC134kraC134Near(res.MarginBase, 10400, 1e-9) {
		t.Fatalf("margin base must be available margin only (10400), got %+v", res)
	}
	if !KRAC134kraC134Near(res.MarginBase+res.Isolated, 10800, 1e-9) {
		t.Fatalf("margin base plus isolated must equal pre-crash total: %+v", res)
	}
	if !KRAC134kraC134Near(res.Available+res.Isolated, 96.29629629629673+400, 1e-9) {
		t.Fatalf("total wealth mismatch: %+v", res)
	}
}

func TestKRAC134KRAClassicC134EvaluateNoIsolation(t *testing.T) {
	flat := KRAC134kraC134TestBars([]float64{100, 100, 100, 100, 100})
	if d := (&KRAC134KRAClassicC134{}).Evaluate(flat, "TEST"); d != nil {
		t.Fatalf("expected nil when no profit was isolated, got %+v", d)
	}
	falling := KRAC134kraC134TestBars([]float64{100, 99, 98, 97, 96})
	if d := (&KRAC134KRAClassicC134{}).Evaluate(falling, "TEST"); d != nil {
		t.Fatalf("expected nil for falling equity, got %+v", d)
	}
}

func TestKRAC134KRAClassicC134EvaluateInvalidEvidence(t *testing.T) {
	if d := (&KRAC134KRAClassicC134{}).Evaluate(KRAC134kraC134TestBars([]float64{100, 102, 104, 106}), "TEST"); d != nil {
		t.Fatalf("expected nil for insufficient bars, got %+v", d)
	}

	badNaN := KRAC134kraC134TestBars([]float64{100, 102, 104, 106, 108})
	badNaN[2].Close = math.NaN()
	if d := (&KRAC134KRAClassicC134{}).Evaluate(badNaN, "TEST"); d != nil {
		t.Fatalf("expected nil for NaN close, got %+v", d)
	}

	badRange := KRAC134kraC134TestBars([]float64{100, 102, 104, 106, 108})
	badRange[1].Low = badRange[1].High + 1
	if d := (&KRAC134KRAClassicC134{}).Evaluate(badRange, "TEST"); d != nil {
		t.Fatalf("expected nil for inconsistent OHLC range, got %+v", d)
	}

	badTime := KRAC134kraC134TestBars([]float64{100, 102, 104, 106, 108})
	badTime[2].OpenTime = badTime[2].CloseTime
	if d := (&KRAC134KRAClassicC134{}).Evaluate(badTime, "TEST"); d != nil {
		t.Fatalf("expected nil for conflicting timestamps, got %+v", d)
	}

	badVolume := KRAC134kraC134TestBars([]float64{100, 102, 104, 106, 108})
	badVolume[1].Volume = -1
	if d := (&KRAC134KRAClassicC134{}).Evaluate(badVolume, "TEST"); d != nil {
		t.Fatalf("expected nil for negative volume, got %+v", d)
	}
}

func TestKRAC134KRAClassicC134EvaluateDeterministicAndPure(t *testing.T) {
	bars := KRAC134kraC134TestBars([]float64{100, 102, 104, 106, 108, 110, 112, 114, 116})
	before := append([]domain.Bar(nil), bars...)
	c := &KRAC134KRAClassicC134{}
	d1 := c.Evaluate(bars, "TEST")
	d2 := c.Evaluate(bars, "TEST")
	if !reflect.DeepEqual(bars, before) {
		t.Fatal("Evaluate modified its input")
	}
	if d1 == nil || d2 == nil || !reflect.DeepEqual(d1, d2) {
		t.Fatalf("Evaluate is not deterministic: %+v vs %+v", d1, d2)
	}
}
