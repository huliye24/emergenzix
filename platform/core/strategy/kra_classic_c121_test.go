package strategy

import (
	"math"
	"reflect"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func KRAC121kraC121TestBar(index int, open, high, low, close, quoteVolume float64) domain.Bar {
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
		Volume:      quoteVolume / close,
		QuoteVolume: quoteVolume,
	}
}

func KRAC121kraC121TrendBars(count int, start, factor, quoteVolume float64) []domain.Bar {
	bars := make([]domain.Bar, 0, count)
	closePrice := start
	for i := 0; i < count; i++ {
		open := closePrice
		closePrice = open * factor
		high := math.Max(open, closePrice) * 1.001
		low := math.Min(open, closePrice) * 0.999
		bars = append(bars, KRAC121kraC121TestBar(i, open, high, low, closePrice, quoteVolume))
	}
	return bars
}

func KRAC121kraC121FlatBars(count int, price, quoteVolume float64) []domain.Bar {
	bars := make([]domain.Bar, 0, count)
	for i := 0; i < count; i++ {
		bars = append(bars, KRAC121kraC121TestBar(i, price, price, price, price, quoteVolume))
	}
	return bars
}

func TestKRAC121KRAClassicC121_StrongAsset(t *testing.T) {
	c := &KRAC121KRAClassicC121{}
	bars := KRAC121kraC121TrendBars(KRAC121kraC121Lookback, 100, 1.02, 5_000_000)

	rs, liquidity, volatility, ok := KRAC121kraC121Metrics(bars)
	if !ok {
		t.Fatal("expected valid metrics for clean rising window")
	}
	if rs < KRAC121kraC121MinRelativeStrength {
		t.Errorf("expected relative strength >= %v, got %v", KRAC121kraC121MinRelativeStrength, rs)
	}
	if math.Abs(liquidity-5_000_000) > 1e-6 {
		t.Errorf("expected liquidity 5000000, got %v", liquidity)
	}
	if volatility > 1e-9 {
		t.Errorf("expected near-zero constant-growth volatility, got %v", volatility)
	}

	decision := c.Evaluate(bars, "TEST")
	if decision == nil {
		t.Fatal("expected a Long decision for a strong asset")
	}
	if decision.Kind != domain.DecisionEnter || decision.Side != domain.Long {
		t.Errorf("expected enter/long, got %s/%s", decision.Kind, decision.Side)
	}
	if decision.Instrument != "TEST" || decision.RiskUSDT != 0 {
		t.Errorf("unexpected instrument/risk: %+v", decision)
	}
	if decision.Confidence != 1.0 || decision.Reason != "C121 StrongAssetScreen" {
		t.Errorf("unexpected confidence/reason: %+v", decision)
	}
}

func TestKRAC121KRAClassicC121_Rejections(t *testing.T) {
	c := &KRAC121KRAClassicC121{}

	if d := c.Evaluate(nil, "TEST"); d != nil {
		t.Errorf("expected nil for empty input, got %+v", d)
	}
	if d := c.Evaluate(KRAC121kraC121TrendBars(KRAC121kraC121Lookback-1, 100, 1.02, 5_000_000), "TEST"); d != nil {
		t.Errorf("expected nil for insufficient history, got %+v", d)
	}
	if d := c.Evaluate(KRAC121kraC121TrendBars(KRAC121kraC121Lookback, 100, 0.98, 5_000_000), "TEST"); d != nil {
		t.Errorf("expected nil for a falling asset, got %+v", d)
	}
	if d := c.Evaluate(KRAC121kraC121FlatBars(KRAC121kraC121Lookback, 100, 5_000_000), "TEST"); d != nil {
		t.Errorf("expected nil for a flat asset, got %+v", d)
	}

	lowLiquidity := KRAC121kraC121TrendBars(KRAC121kraC121Lookback, 100, 1.02, 100)
	if d := c.Evaluate(lowLiquidity, "TEST"); d != nil {
		t.Errorf("expected nil for low quote liquidity, got %+v", d)
	}

	highVolatility := KRAC121kraC121FlatBars(KRAC121kraC121Lookback-1, 100, 5_000_000)
	highVolatility = append(highVolatility, KRAC121kraC121TestBar(KRAC121kraC121Lookback-1, 100, 150, 100, 150, 5_000_000))
	if d := c.Evaluate(highVolatility, "TEST"); d != nil {
		t.Errorf("expected nil for excessive historical volatility, got %+v", d)
	}
}

func TestKRAC121KRAClassicC121_InvalidEvidence(t *testing.T) {
	base := KRAC121kraC121TrendBars(KRAC121kraC121Lookback, 100, 1.02, 5_000_000)
	cases := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{name: "nan close", mutate: func(b []domain.Bar) { b[5].Close = math.NaN() }},
		{name: "nonpositive close", mutate: func(b []domain.Bar) { b[5].Close = 0 }},
		{name: "above price cap", mutate: func(b []domain.Bar) { b[5].Close = KRAC121kraC121MaxPrice + 1 }},
		{name: "high below low", mutate: func(b []domain.Bar) { b[5].High = b[5].Low - 1 }},
		{name: "negative quote volume", mutate: func(b []domain.Bar) { b[5].QuoteVolume = -1 }},
		{name: "negative volume", mutate: func(b []domain.Bar) { b[5].Volume = -1 }},
		{name: "unsorted times", mutate: func(b []domain.Bar) { b[3], b[4] = b[4], b[3] }},
		{name: "instrument mismatch", mutate: func(b []domain.Bar) { b[5].Instrument = "OTHER" }},
		{name: "zero duration", mutate: func(b []domain.Bar) { b[5].CloseTime = b[5].OpenTime }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := append([]domain.Bar(nil), base...)
			tc.mutate(bars)
			if d := (&KRAC121KRAClassicC121{}).Evaluate(bars, "TEST"); d != nil {
				t.Errorf("expected nil for invalid evidence, got %+v", d)
			}
		})
	}
}

func TestKRAC121KRAClassicC121_NoLookaheadAndNoMutation(t *testing.T) {
	c := &KRAC121KRAClassicC121{}
	base := KRAC121kraC121TrendBars(KRAC121kraC121Lookback, 100, 1.02, 5_000_000)
	baseCopy := append([]domain.Bar(nil), base...)

	first := c.Evaluate(base, "TEST")
	if first == nil || first.Side != domain.Long {
		t.Fatalf("expected long screen on prefix, got %+v", first)
	}

	future := make([]domain.Bar, 0, 5)
	lastClose := base[len(base)-1].Close
	for i := 0; i < 5; i++ {
		open := lastClose
		closePrice := open * 0.9
		high := math.Max(open, closePrice) * 1.001
		low := math.Min(open, closePrice) * 0.999
		future = append(future, KRAC121kraC121TestBar(len(base)+i, open, high, low, closePrice, 5_000_000))
		lastClose = closePrice
	}
	full := append(append([]domain.Bar(nil), base...), future...)

	if fullDecision := c.Evaluate(full, "TEST"); fullDecision != nil {
		t.Errorf("expected later crash window to fail the screen, got %+v", fullDecision)
	}
	repeated := c.Evaluate(base, "TEST")
	if !reflect.DeepEqual(first, repeated) {
		t.Errorf("repeated evaluation changed: %+v vs %+v", first, repeated)
	}
	if !reflect.DeepEqual(base, baseCopy) {
		t.Error("Evaluate mutated its input slice")
	}
}
