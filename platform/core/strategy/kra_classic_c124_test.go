package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func KRAC124kraC124TestBar(index int, price, volume float64) domain.Bar {
	closeTime := int64(index+1) * 60_000
	return domain.Bar{
		Instrument:  "TEST",
		Interval:    "1m",
		OpenTime:    closeTime - 60_000,
		CloseTime:   closeTime,
		Open:        price,
		High:        price * 1.001,
		Low:         price * 0.999,
		Close:       price,
		Volume:      volume,
		QuoteVolume: price * volume,
	}
}

func KRAC124kraC124FlatBar(index int, price float64) domain.Bar {
	closeTime := int64(index+1) * 60_000
	return domain.Bar{
		Instrument:  "TEST",
		Interval:    "1m",
		OpenTime:    closeTime - 60_000,
		CloseTime:   closeTime,
		Open:        price,
		High:        price,
		Low:         price,
		Close:       price,
		Volume:      1,
		QuoteVolume: price,
	}
}

func KRAC124kraC124TrendBars(count int, start, step, volume float64) []domain.Bar {
	bars := make([]domain.Bar, 0, count)
	for i := 0; i < count; i++ {
		bars = append(bars, KRAC124kraC124TestBar(i, start+float64(i)*step, volume))
	}
	return bars
}

func KRAC124kraC124DivergentBars(firstPrice float64, tail []float64) []domain.Bar {
	bars := make([]domain.Bar, 0, KRAC124kraC124Period+len(tail))
	bars = append(bars, KRAC124kraC124TestBar(0, firstPrice, 1e9))
	for i := 1; i < KRAC124kraC124Period; i++ {
		bars = append(bars, KRAC124kraC124TestBar(i, 100, 1))
	}
	for i, price := range tail {
		bars = append(bars, KRAC124kraC124TestBar(KRAC124kraC124Period+i, price, 1))
	}
	return bars
}

func TestKRAC124KRAClassicC124_Confluence(t *testing.T) {
	c := &KRAC124KRAClassicC124{}

	longBars := KRAC124kraC124TrendBars(25, 100, 1, 10)
	if got := KRAC124kraC124EMASide(longBars); got != domain.Long {
		t.Errorf("expected EMA baseline long, got %s", got)
	}
	if got := KRAC124kraC124AVWAPSide(longBars); got != domain.Long {
		t.Errorf("expected AVWAP baseline long, got %s", got)
	}
	longDecision := c.Evaluate(longBars, "TEST")
	if longDecision == nil || longDecision.Side != domain.Long {
		t.Fatalf("expected combined long decision, got %+v", longDecision)
	}
	if longDecision.Kind != domain.DecisionEnter || longDecision.Instrument != "TEST" ||
		longDecision.RiskUSDT != 0 || longDecision.Confidence != 1.0 ||
		longDecision.Reason != "C124 EMA-AVWAP Confluence" {
		t.Errorf("unexpected decision fields: %+v", longDecision)
	}

	shortBars := KRAC124kraC124TrendBars(25, 124, -1, 10)
	if got := KRAC124kraC124EMASide(shortBars); got != domain.Short {
		t.Errorf("expected EMA baseline short, got %s", got)
	}
	if got := KRAC124kraC124AVWAPSide(shortBars); got != domain.Short {
		t.Errorf("expected AVWAP baseline short, got %s", got)
	}
	shortDecision := c.Evaluate(shortBars, "TEST")
	if shortDecision == nil || shortDecision.Side != domain.Short {
		t.Fatalf("expected combined short decision, got %+v", shortDecision)
	}
}

func TestKRAC124KRAClassicC124_SingleFactorsDisagree(t *testing.T) {
	c := &KRAC124KRAClassicC124{}

	emaOnly := KRAC124kraC124DivergentBars(200, []float64{110, 112, 114, 116, 118})
	if got := KRAC124kraC124EMASide(emaOnly); got != domain.Long {
		t.Errorf("expected single EMA long, got %s", got)
	}
	if got := KRAC124kraC124AVWAPSide(emaOnly); got != domain.Short {
		t.Errorf("expected single AVWAP short, got %s", got)
	}
	if d := c.Evaluate(emaOnly, "TEST"); d != nil {
		t.Errorf("expected nil when EMA and AVWAP disagree, got %+v", d)
	}

	avwapOnly := KRAC124kraC124DivergentBars(1, []float64{96, 94, 92, 90, 88})
	if got := KRAC124kraC124EMASide(avwapOnly); got != domain.Short {
		t.Errorf("expected single EMA short, got %s", got)
	}
	if got := KRAC124kraC124AVWAPSide(avwapOnly); got != domain.Long {
		t.Errorf("expected single AVWAP long, got %s", got)
	}
	if d := c.Evaluate(avwapOnly, "TEST"); d != nil {
		t.Errorf("expected nil when EMA and AVWAP disagree, got %+v", d)
	}
}

func TestKRAC124KRAClassicC124_FlatBoundary(t *testing.T) {
	bars := make([]domain.Bar, 0, KRAC124kraC124Period)
	for i := 0; i < KRAC124kraC124Period; i++ {
		bars = append(bars, KRAC124kraC124FlatBar(i, 100))
	}
	if d := (&KRAC124KRAClassicC124{}).Evaluate(bars, "TEST"); d != nil {
		t.Errorf("expected nil when close equals both indicators, got %+v", d)
	}
	if got := KRAC124kraC124EMASide(bars); got != domain.Flat {
		t.Errorf("expected flat EMA comparison, got %s", got)
	}
	if got := KRAC124kraC124AVWAPSide(bars); got != domain.Flat {
		t.Errorf("expected flat AVWAP comparison, got %s", got)
	}
}

func TestKRAC124KRAClassicC124_InvalidEvidence(t *testing.T) {
	c := &KRAC124KRAClassicC124{}
	if d := c.Evaluate(KRAC124kraC124TrendBars(KRAC124kraC124Period-1, 100, 1, 10), "TEST"); d != nil {
		t.Errorf("expected nil for insufficient history, got %+v", d)
	}
	if d := c.Evaluate(nil, "TEST"); d != nil {
		t.Errorf("expected nil for empty input, got %+v", d)
	}

	base := KRAC124kraC124TrendBars(25, 100, 1, 10)
	cases := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{name: "nan close", mutate: func(b []domain.Bar) { b[5].Close = math.NaN() }},
		{name: "nonpositive price", mutate: func(b []domain.Bar) { b[5].Close = 0 }},
		{name: "above price cap", mutate: func(b []domain.Bar) { b[5].Close = KRAC124kraC124MaxPrice + 1 }},
		{name: "high below low", mutate: func(b []domain.Bar) { b[5].High = b[5].Low - 1 }},
		{name: "close outside range", mutate: func(b []domain.Bar) { b[5].Close = b[5].High + 1 }},
		{name: "negative volume", mutate: func(b []domain.Bar) { b[5].Volume = -1 }},
		{name: "zero total volume", mutate: func(b []domain.Bar) {
			for i := range b {
				b[i].Volume = 0
			}
		}},
		{name: "unsorted times", mutate: func(b []domain.Bar) { b[3], b[4] = b[4], b[3] }},
		{name: "instrument mismatch", mutate: func(b []domain.Bar) { b[5].Instrument = "OTHER" }},
		{name: "zero duration", mutate: func(b []domain.Bar) { b[5].CloseTime = b[5].OpenTime }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := append([]domain.Bar(nil), base...)
			tc.mutate(bars)
			if d := c.Evaluate(bars, "TEST"); d != nil {
				t.Errorf("expected nil for invalid evidence, got %+v", d)
			}
		})
	}
}

func TestKRAC124KRAClassicC124_NoMutationAndDeterministic(t *testing.T) {
	c := &KRAC124KRAClassicC124{}
	bars := KRAC124kraC124TrendBars(25, 100, 1, 10)
	original := append([]domain.Bar(nil), bars...)

	first := c.Evaluate(bars, "TEST")
	second := c.Evaluate(bars, "TEST")
	if first == nil || second == nil {
		t.Fatal("expected valid decisions on repeated evaluation")
	}
	if !reflect.DeepEqual(first, second) {
		t.Errorf("repeated evaluation changed: %+v vs %+v", first, second)
	}
	if !reflect.DeepEqual(bars, original) {
		t.Error("Evaluate mutated its input slice")
	}
}
