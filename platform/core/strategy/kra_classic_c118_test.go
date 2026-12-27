package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func KRAC118kraC118TestBar(index int, open, high, low, close, volume float64) domain.Bar {
	closeTime := int64(index+1) * 60_000
	return domain.Bar{
		Instrument:  "TEST",
		Interval:    "1m",
		OpenTime:    closeTime - 60_000,
		CloseTime:   closeTime,
		Open:        open,
		High:        high,
		Low:         low,
		Close:       close,
		Volume:      volume,
		QuoteVolume: volume * close,
	}
}

func KRAC118kraC118Baseline() []domain.Bar {
	bars := make([]domain.Bar, 0, KRAC118kraC118Lookback)
	for i := 0; i < KRAC118kraC118Lookback; i++ {
		price := 100.0
		if i%2 == 1 {
			price = 101
		}
		bars = append(bars, KRAC118kraC118TestBar(i, price, price+0.25, price-0.25, price, 1000))
	}
	return bars
}

func KRAC118kraC118UpTrigger() []domain.Bar {
	return append(KRAC118kraC118Baseline(), KRAC118kraC118TestBar(KRAC118kraC118Lookback, 108, 112, 100, 100, 1000))
}

func KRAC118kraC118DownTrigger() []domain.Bar {
	return append(KRAC118kraC118Baseline(), KRAC118kraC118TestBar(KRAC118kraC118Lookback, 92, 102.5, 89, 102.5, 1000))
}

func TestKRAC118KRAClassicC118_Reversal(t *testing.T) {
	c := &KRAC118KRAClassicC118{}

	upDecision := c.Evaluate(KRAC118kraC118UpTrigger(), "TEST")
	if upDecision == nil || upDecision.Side != domain.Short {
		t.Fatalf("expected short exhaustion reversal, got %+v", upDecision)
	}
	if upDecision.Kind != domain.DecisionEnter || upDecision.Instrument != "TEST" ||
		upDecision.RiskUSDT != 0 || upDecision.Confidence != 1.0 ||
		upDecision.Reason != "C118 ImpulseExhaustionReversal" {
		t.Errorf("unexpected decision fields: %+v", upDecision)
	}

	downDecision := c.Evaluate(KRAC118kraC118DownTrigger(), "TEST")
	if downDecision == nil || downDecision.Side != domain.Long {
		t.Fatalf("expected long exhaustion reversal, got %+v", downDecision)
	}
	if downDecision.Kind != domain.DecisionEnter || downDecision.Instrument != "TEST" ||
		downDecision.RiskUSDT != 0 || downDecision.Confidence != 1.0 ||
		downDecision.Reason != "C118 ImpulseExhaustionReversal" {
		t.Errorf("unexpected decision fields: %+v", downDecision)
	}
}

func TestKRAC118KRAClassicC118_NoSignal(t *testing.T) {
	c := &KRAC118KRAClassicC118{}

	continuation := append(KRAC118kraC118Baseline(), KRAC118kraC118TestBar(KRAC118kraC118Lookback, 104, 112, 103, 111, 1000))
	if d := c.Evaluate(continuation, "TEST"); d != nil {
		t.Errorf("expected nil for an overextended continuation bar, got %+v", d)
	}

	calm := append(KRAC118kraC118Baseline(), KRAC118kraC118TestBar(KRAC118kraC118Lookback, 100, 101, 100, 100.5, 1000))
	if d := c.Evaluate(calm, "TEST"); d != nil {
		t.Errorf("expected nil for a calm bar, got %+v", d)
	}

	flatBaseline := make([]domain.Bar, 0, KRAC118kraC118Lookback+1)
	for i := 0; i < KRAC118kraC118Lookback; i++ {
		flatBaseline = append(flatBaseline, KRAC118kraC118TestBar(i, 100, 100, 100, 100, 1000))
	}
	flatBaseline = append(flatBaseline, KRAC118kraC118TestBar(KRAC118kraC118Lookback, 108, 112, 100, 100, 1000))
	if d := c.Evaluate(flatBaseline, "TEST"); d != nil {
		t.Errorf("expected nil when baseline dispersion is zero, got %+v", d)
	}

	if d := c.Evaluate(KRAC118kraC118Baseline(), "TEST"); d != nil {
		t.Errorf("expected nil for insufficient bars, got %+v", d)
	}
	if d := c.Evaluate(nil, "TEST"); d != nil {
		t.Errorf("expected nil for empty input, got %+v", d)
	}
}

func TestKRAC118KRAClassicC118_InvalidEvidence(t *testing.T) {
	base := KRAC118kraC118UpTrigger()
	cases := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{name: "nan close", mutate: func(b []domain.Bar) { b[5].Close = math.NaN() }},
		{name: "nonpositive price", mutate: func(b []domain.Bar) { b[5].Close = 0 }},
		{name: "above price cap", mutate: func(b []domain.Bar) { b[5].High = KRAC118kraC118MaxPrice + 1 }},
		{name: "high below low", mutate: func(b []domain.Bar) { b[5].High = b[5].Low - 1 }},
		{name: "close outside range", mutate: func(b []domain.Bar) { b[5].Close = b[5].High + 1 }},
		{name: "negative volume", mutate: func(b []domain.Bar) { b[5].Volume = -1 }},
		{name: "negative quote volume", mutate: func(b []domain.Bar) { b[5].QuoteVolume = -1 }},
		{name: "unsorted times", mutate: func(b []domain.Bar) { b[3], b[4] = b[4], b[3] }},
		{name: "instrument mismatch", mutate: func(b []domain.Bar) { b[5].Instrument = "OTHER" }},
		{name: "zero duration", mutate: func(b []domain.Bar) { b[5].CloseTime = b[5].OpenTime }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := append([]domain.Bar(nil), base...)
			tc.mutate(bars)
			if d := (&KRAC118KRAClassicC118{}).Evaluate(bars, "TEST"); d != nil {
				t.Errorf("expected nil for invalid evidence, got %+v", d)
			}
		})
	}
}

func TestKRAC118KRAClassicC118_NoLookaheadAndNoMutation(t *testing.T) {
	c := &KRAC118KRAClassicC118{}
	prefix := KRAC118kraC118UpTrigger()
	prefixCopy := append([]domain.Bar(nil), prefix...)

	first := c.Evaluate(prefix, "TEST")
	if first == nil || first.Side != domain.Short {
		t.Fatalf("expected short signal on prefix, got %+v", first)
	}

	full := append([]domain.Bar(nil), prefix...)
	for i := 0; i < 3; i++ {
		full = append(full, KRAC118kraC118TestBar(len(prefix)+i, 100, 101, 100, 100.5, 1000))
	}
	if d := c.Evaluate(full, "TEST"); d != nil {
		t.Errorf("expected nil when the final bar is calm, got %+v", d)
	}
	repeated := c.Evaluate(prefix, "TEST")
	if !reflect.DeepEqual(first, repeated) {
		t.Errorf("repeated evaluation changed: %+v vs %+v", first, repeated)
	}
	if !reflect.DeepEqual(prefix, prefixCopy) {
		t.Error("Evaluate mutated its input slice")
	}
}
