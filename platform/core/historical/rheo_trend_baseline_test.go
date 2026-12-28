package historical

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func rheoFixture(n int) []RHEODailyBar {
	t := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	b := make([]RHEODailyBar, n)
	for i := range b {
		day := t.Add(time.Duration(i) * rheoDay)
		b[i] = RHEODailyBar{Day: day, AvailableAt: day.Add(rheoDay), BaseAsset: "BTC", Open: 100 + float64(i), Close: 100 + float64(i), QuoteVolume: 100, TakerBuyQuote: 60, FlowKnown: true}
	}
	return b
}

func rheoAlmost(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-12 {
		t.Fatalf("got %g want %g", got, want)
	}
}
func rheoGet(t *testing.T, b []RHEODailyBar, asOf time.Time, m RHEOBaselineMode) RHEODecision {
	t.Helper()
	d, err := RHEOTrendAt(b, asOf, m)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestRHEOBaselineDualAndExactBoundary(t *testing.T) {
	b := rheoFixture(100)
	asOf := b[92].Day
	d := rheoGet(t, b, asOf, RHEODualTrend)
	if !d.Known || d.Weight != 1 || !d.SignalDay.Equal(b[90].Day) || d.FlowKnown {
		t.Fatalf("%+v", d)
	}
	rheoAlmost(t, d.Return90, math.Log(190.0/100.0))
	rheoAlmost(t, d.Return30, math.Log(190.0/160.0))
	b[90].Close = b[60].Close
	if d = rheoGet(t, b, asOf, RHEODualTrend); !d.Known || d.Weight != 0 {
		t.Fatalf("%+v", d)
	}
	if d = rheoGet(t, b, asOf, RHEOTrend90); !d.Known || d.Weight != 1 {
		t.Fatalf("%+v", d)
	}
	b[90].Close = b[0].Close
	if d = rheoGet(t, b, asOf, RHEOTrend90); !d.Known || d.Weight != 0 {
		t.Fatalf("%+v", d)
	}
}

func TestRHEOBaselineFutureBarsCannotAffectDecision(t *testing.T) {
	b := rheoFixture(100)
	asOf := b[92].Day
	want := rheoGet(t, b, asOf, RHEODualFlow)
	// Signal day is 90; even t-1's close cannot enter.
	for i := 91; i < len(b); i++ {
		b[i].Close = math.NaN()
		b[i].AvailableAt = time.Time{}
		b[i].QuoteVolume = math.Inf(1)
	}
	b = append(b, b[99]) // duplicate future also irrelevant to this as-of decision.
	got := rheoGet(t, b, asOf, RHEODualFlow)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("future leakage: got %+v want %+v", got, want)
	}
	// Availability equal to decision is allowed; after it is not.
	b[90].AvailableAt = asOf
	if d := rheoGet(t, b, asOf, RHEODualTrend); !d.Known {
		t.Fatalf("%+v", d)
	}
	b[90].AvailableAt = asOf.Add(time.Nanosecond)
	if d := rheoGet(t, b, asOf, RHEODualTrend); d.Known || d.Reason != "time_unavailable" || d.Weight != 0 {
		t.Fatalf("%+v", d)
	}
	b[90].AvailableAt = b[90].Day.Add(rheoDay - time.Nanosecond)
	if d := rheoGet(t, b, asOf, RHEODualTrend); d.Known {
		t.Fatalf("unclosed bar %+v", d)
	}
}

func TestRHEOBaselineMissingDuplicateInvalid(t *testing.T) {
	b := rheoFixture(100)
	asOf := b[92].Day
	if d := rheoGet(t, b[1:], asOf, RHEODualTrend); d.Known || d.Reason != "missing_history" {
		t.Fatalf("%+v", d)
	}
	cp := append([]RHEODailyBar(nil), b...)
	cp = append(cp, b[0])
	if _, err := RHEOTrendAt(cp, asOf, RHEODualTrend); err == nil {
		t.Fatal("duplicate admitted")
	}
	for _, v := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		cp = append([]RHEODailyBar(nil), b...)
		cp[1].Close = v
		if d := rheoGet(t, cp, asOf, RHEODualTrend); d.Known || d.Reason != "invalid_close" {
			t.Fatalf("%+v", d)
		}
	}
	if _, err := RHEOTrendAt(b, asOf.Add(time.Second), RHEODualTrend); err == nil {
		t.Fatal("off-grid decision")
	}
	if _, err := RHEOTrendAt(b, asOf, "invalid"); err == nil {
		t.Fatal("invalid mode")
	}
}

func TestRHEOBaselineFlowMissingIsNotPriceMissing(t *testing.T) {
	b := rheoFixture(100)
	asOf := b[92].Day
	d := rheoGet(t, b, asOf, RHEODualFlow)
	if !d.Known || !d.FlowKnown || d.Weight != 1 {
		t.Fatalf("%+v", d)
	}
	rheoAlmost(t, d.Flow7, .2)
	b[89].FlowKnown = false
	if d = rheoGet(t, b, asOf, RHEODualTrend); !d.Known || d.Weight != 1 {
		t.Fatalf("%+v", d)
	}
	if d = rheoGet(t, b, asOf, RHEODualFlow); d.Known || d.Weight != 0 || d.Reason != "flow_unavailable" {
		t.Fatalf("%+v", d)
	}
	for i := 84; i <= 90; i++ {
		b[i].FlowKnown = true
		b[i].TakerBuyQuote = 50
	}
	if d = rheoGet(t, b, asOf, RHEODualFlow); !d.Known || d.Weight != 0 {
		t.Fatalf("zero imbalance %+v", d)
	}
	for i := 84; i <= 90; i++ {
		b[i].QuoteVolume = 0
		b[i].TakerBuyQuote = 0
	}
	if d = rheoGet(t, b, asOf, RHEODualFlow); d.Known || d.Reason != "zero_flow_denominator" {
		t.Fatalf("%+v", d)
	}
	for i := 84; i <= 90; i++ {
		b[i].QuoteVolume = math.MaxFloat64
		b[i].TakerBuyQuote = math.MaxFloat64 * .75
	}
	if d = rheoGet(t, b, asOf, RHEODualFlow); !d.Known || d.Weight != 1 {
		t.Fatalf("scaled flow %+v", d)
	}
	b[89].TakerBuyQuote = math.Inf(1)
	if d = rheoGet(t, b, asOf, RHEODualFlow); d.Known {
		t.Fatalf("invalid flow %+v", d)
	}
}

func TestRHEOBaselineReplayHandCalculated(t *testing.T) {
	b := rheoFixture(3)
	b[0].Open = 100
	b[1].Open = 110
	b[2].Open = 99
	r, err := RHEOReplaySpot(b, b[0].Day, b[2].Day, RHEOHold, .01)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Complete || r.Days != 2 || r.ExposedDays != 2 || r.PositionChanges != 2 || !r.SharpeKnown {
		t.Fatalf("%+v", r)
	}
	rheoAlmost(t, r.Equity, .99*1.1*.9*.99)
	rheoAlmost(t, r.Steps[0].Equity, .99*1.1)
	rheoAlmost(t, r.Steps[1].CostRate, .01)
	rheoAlmost(t, r.MaxDrawdown, 1-.9*.99)
	c, err := RHEOReplaySpot(b, b[0].Day, b[2].Day, RHEOCash, .01)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Complete || c.PositionChanges != 0 || c.ExposedDays != 0 || c.SharpeKnown || c.Equity != 1 || c.MaxDrawdown != 0 {
		t.Fatalf("%+v", c)
	}
}

func TestRHEOBaselineReplayUnknownAndNoMutation(t *testing.T) {
	b := rheoFixture(96)
	before := append([]RHEODailyBar(nil), b...)
	r, err := RHEOReplaySpot(b, b[91].Day, b[95].Day, RHEODualTrend, .001)
	if err != nil {
		t.Fatal(err)
	}
	if r.Complete || r.UnknownDays != 1 || r.Days != 4 || r.ExposedDays != 3 || r.PositionChanges != 2 {
		t.Fatalf("%+v", r)
	}
	want := (1 - .001) * (b[95].Open / b[92].Open) * (1 - .001)
	rheoAlmost(t, r.Equity, want)
	if !reflect.DeepEqual(b, before) {
		t.Fatal("caller data mutated")
	}
	if r.Steps[0].Decision.Known || r.Steps[0].Decision.Weight != 0 {
		t.Fatal("unknown not flat")
	}
	repeat, err := RHEOReplaySpot(b, b[91].Day, b[95].Day, RHEODualTrend, .001)
	if err != nil || !reflect.DeepEqual(r, repeat) {
		t.Fatal("non-deterministic replay")
	}
}

func TestRHEOBaselineReplayRejectsInvalidInputs(t *testing.T) {
	b := rheoFixture(4)
	s, e := b[0].Day, b[3].Day
	for _, fee := range []float64{-1, 1, math.NaN(), math.Inf(1)} {
		if _, err := RHEOReplaySpot(b, s, e, RHEOHold, fee); err == nil {
			t.Fatal("invalid fee")
		}
	}
	if _, err := RHEOReplaySpot(b, s, s, RHEOCash, 0); err == nil {
		t.Fatal("empty window")
	}
	if _, err := RHEOReplaySpot(b, s, e.Add(time.Second), RHEOCash, 0); err == nil {
		t.Fatal("off-grid end")
	}
	if _, err := RHEOReplaySpot(b[:3], s, e, RHEOHold, 0); err == nil {
		t.Fatal("missing boundary")
	}
	if _, err := RHEOReplaySpot(append([]RHEODailyBar{b[0]}, b[2:]...), s, e, RHEOHold, 0); err == nil {
		t.Fatal("missing middle")
	}
	b[1].Open = math.NaN()
	if _, err := RHEOReplaySpot(b, s, e, RHEOCash, 0); err == nil {
		t.Fatal("invalid quote even in cash comparison")
	}
}

func TestRHEOBaselineReplayCrashRatio(t *testing.T) {
	b := rheoFixture(2)
	b[0].Open = 1
	b[1].Open = 1e-17
	got, err := RHEOReplaySpot(b, b[0].Day, b[1].Day, RHEOHold, 0)
	if err != nil || got.Equity != b[1].Open {
		t.Fatalf("ratio lost precision: %.18g, %v", got.Equity, err)
	}
}

func TestRHEOBaselineExactFlowSign(t *testing.T) {
	b := rheoFixture(100)
	for i := 84; i <= 90; i++ {
		b[i].QuoteVolume = 0
		b[i].TakerBuyQuote = 0
	}
	b[90].QuoteVolume = 1
	b[90].TakerBuyQuote = .5
	b[89].QuoteVolume = 1e-17
	b[89].TakerBuyQuote = 1e-17
	d := rheoGet(t, b, b[92].Day, RHEODualFlow)
	if !d.Known || d.Weight != 1 || !(d.Flow7 > 0) || d.FlowSign != 1 {
		t.Fatalf("positive signed flow lost: %+v", d)
	}
	b[89].TakerBuyQuote = 0
	d = rheoGet(t, b, b[92].Day, RHEODualFlow)
	if !d.Known || d.Weight != 0 || !(d.Flow7 < 0) || d.FlowSign != -1 {
		t.Fatalf("negative signed flow lost: %+v", d)
	}
}
func TestRHEOBaselineWrappedGrid(t *testing.T) {
	s := int64(math.MaxInt64)
	s -= s % 86400
	wrapped := time.Unix(s, 0).UTC()
	if !wrapped.Before(time.Unix(0, 0).UTC()) {
		t.Fatal("expected wrapped timestamp fixture")
	}
	if _, err := RHEOTrendAt(nil, wrapped, RHEOCash); err == nil {
		t.Fatal("wrapped daily grid accepted")
	}
}
func TestRHEOBaselineCanonicalUTC(t *testing.T) {
	b := rheoFixture(100)
	if _, err := RHEOTrendAt(b, b[92].Day.In(time.FixedZone("other", 0)), RHEOCash); err == nil {
		t.Fatal("noncanonical UTC decision accepted")
	}
	b[90].AvailableAt = b[92].Day.In(time.FixedZone("other", 0))
	if d := rheoGet(t, b, b[92].Day, RHEODualTrend); d.Known {
		t.Fatal("noncanonical availability accepted")
	}
}
func TestRHEOBaselineBTCOnly(t *testing.T) {
	b := rheoFixture(100)
	b[90].BaseAsset = "ETH"
	if _, err := RHEOTrendAt(b, b[92].Day, RHEODualTrend); err == nil {
		t.Fatal("non-BTC observation accepted")
	}
	b[90].BaseAsset = "BTC"
	b[99].BaseAsset = "ETH"
	if d := rheoGet(t, b, b[92].Day, RHEODualTrend); !d.Known || d.Weight != 1 {
		t.Fatal("future irrelevant asset changed prior decision")
	}
}
