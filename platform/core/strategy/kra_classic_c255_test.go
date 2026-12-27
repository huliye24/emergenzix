package strategy

import (
	"math"
	"reflect"
	"sort"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func kraC255TestBars(series map[string][]float64) []domain.Bar {
	names := make([]string, 0, len(series))
	for name := range series {
		names = append(names, name)
	}
	sort.Strings(names)
	const step int64 = 3_600_000
	bars := make([]domain.Bar, 0)
	for _, name := range names {
		closes := series[name]
		for i, closing := range closes {
			opening := closing
			if i > 0 {
				opening = closes[i-1]
			}
			bars = append(bars, domain.Bar{
				Instrument: name,
				Interval:   "1h",
				OpenTime:   int64(i) * step,
				CloseTime:  int64(i)*step + step - 1,
				Open:       opening,
				High:       math.Max(opening, closing) * 1.01,
				Low:        math.Min(opening, closing) * 0.99,
				Close:      closing,
				Volume:     10,
			})
		}
	}
	return bars
}

func kraC255TestLeaderSeries() map[string][]float64 {
	return map[string][]float64{
		"SOLUSDT": {100, 110, 120}, // +20%
		"ETHUSDT": {100, 102, 105}, // +5%
		"BTCUSDT": {100, 101, 102}, // +2%
	}
}

func TestKRA568KRAClassicC255LeaderBeatsEqualWeightAndBTC(t *testing.T) {
	decision := (&KRAClassicC255{}).Evaluate(kraC255TestBars(kraC255TestLeaderSeries()), "SOLUSDT")
	if decision == nil {
		t.Fatal("expected a sector-leader decision, got nil")
	}
	if decision.Kind != domain.DecisionEnter || decision.Side != domain.Long {
		t.Fatalf("got kind=%s side=%s, want enter/long", decision.Kind, decision.Side)
	}
	if decision.Instrument != "SOLUSDT" || decision.RiskUSDT != 0 {
		t.Fatalf("instrument=%q risk=%v", decision.Instrument, decision.RiskUSDT)
	}
	if !(decision.Confidence > 0 && decision.Confidence <= 1) {
		t.Fatalf("confidence = %v, want(0,1]", decision.Confidence)
	}
	if decision.Reason != "C255 SectorLeaderRelativeStrength" {
		t.Fatalf("reason = %q", decision.Reason)
	}
}

func TestKRA568KRAClassicC255NonLeaderReturnsNil(t *testing.T) {
	bars := kraC255TestBars(kraC255TestLeaderSeries())
	if got := (&KRAClassicC255{}).Evaluate(bars, "ETHUSDT"); got != nil {
		t.Fatalf("expected nil for non-leader, got %+v", got)
	}
}

func TestKRA568KRAClassicC255LeaderBelowBTCReturnsNil(t *testing.T) {
	series := map[string][]float64{
		"SOLUSDT": {100, 110, 120}, // +20% sector leader
		"ETHUSDT": {100, 102, 105}, // +5%
		"BTCUSDT": {100, 130, 150}, // +50% benchmark outruns the leader
	}
	if got := (&KRAClassicC255{}).Evaluate(kraC255TestBars(series), "SOLUSDT"); got != nil {
		t.Fatalf("expected nil when BTC outruns the leader, got %+v", got)
	}
}

func TestKRA568KRAClassicC255PeerTieReturnsNil(t *testing.T) {
	series := map[string][]float64{
		"SOLUSDT": {100, 110, 120},
		"ETHUSDT": {100, 110, 120}, // tied with the target
		"BTCUSDT": {100, 101, 102},
	}
	if got := (&KRAClassicC255{}).Evaluate(kraC255TestBars(series), "SOLUSDT"); got != nil {
		t.Fatalf("expected nil for tied leaders, got %+v", got)
	}
}

func TestKRA568KRAClassicC255MissingBTCBaselineReturnsNil(t *testing.T) {
	series := map[string][]float64{
		"SOLUSDT": {100, 110, 120},
		"ETHUSDT": {100, 102, 105},
	}
	if got := (&KRAClassicC255{}).Evaluate(kraC255TestBars(series), "SOLUSDT"); got != nil {
		t.Fatalf("expected nil without BTC baseline, got %+v", got)
	}
}

func TestKRA568KRAClassicC255TargetBTCAndSingleMemberReturnNil(t *testing.T) {
	bars := kraC255TestBars(kraC255TestLeaderSeries())
	if got := (&KRAClassicC255{}).Evaluate(bars, "BTCUSDT"); got != nil {
		t.Fatalf("expected nil when target is the benchmark, got %+v", got)
	}
	onlyOneMember := map[string][]float64{
		"SOLUSDT": {100, 110, 120},
		"BTCUSDT": {100, 101, 102},
	}
	if got := (&KRAClassicC255{}).Evaluate(kraC255TestBars(onlyOneMember), "SOLUSDT"); got != nil {
		t.Fatalf("expected nil with a single sector member, got %+v", got)
	}
}

func TestKRA568KRAClassicC255InsufficientOrUnalignedReturnsNil(t *testing.T) {
	short := map[string][]float64{
		"SOLUSDT": {100, 120},
		"ETHUSDT": {100, 105},
		"BTCUSDT": {100, 102},
	}
	if got := (&KRAClassicC255{}).Evaluate(kraC255TestBars(short), "SOLUSDT"); got != nil {
		t.Fatalf("expected nil for two-bar series, got %+v", got)
	}
	if got := (&KRAClassicC255{}).Evaluate(kraC255TestBars(kraC255TestLeaderSeries()), ""); got != nil {
		t.Fatalf("expected nil for empty instrument, got %+v", got)
	}
	// Same lengths but one CloseTime shifted breaks the shared grid.
	bars := kraC255TestBars(kraC255TestLeaderSeries())
	for i := range bars {
		if bars[i].Instrument == "ETHUSDT" && bars[i].CloseTime == 2*3_600_000-1 {
			bars[i].CloseTime += 1
		}
	}
	if got := (&KRAClassicC255{}).Evaluate(bars, "SOLUSDT"); got != nil {
		t.Fatalf("expected nil for misaligned CloseTime grid, got %+v", got)
	}
}

func TestKRA568KRAClassicC255InvalidEvidenceReturnsNil(t *testing.T) {
	cases := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{"nan close", func(b []domain.Bar) { b[0].Close = math.NaN() }},
		{"inf high", func(b []domain.Bar) { b[1].High = math.Inf(1) }},
		{"high below low", func(b []domain.Bar) { b[0].High = 1 }},
		{"zero volume", func(b []domain.Bar) { b[2].Volume = 0 }},
		{"missing instrument", func(b []domain.Bar) { b[0].Instrument = "" }},
		{"open after close", func(b []domain.Bar) { b[0].OpenTime = b[0].CloseTime }},
		{"unsorted series", func(b []domain.Bar) {
			for i := range b {
				if b[i].Instrument == "SOLUSDT" {
					b[0], b[2] = b[2], b[0]
					return
				}
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := kraC255TestBars(kraC255TestLeaderSeries())
			tc.mutate(bars)
			if got := (&KRAClassicC255{}).Evaluate(bars, "SOLUSDT"); got != nil {
				t.Fatalf("expected nil, got %+v", got)
			}
		})
	}
}

func TestKRA568KRAClassicC255DeterministicAndInputUnchanged(t *testing.T) {
	bars := kraC255TestBars(kraC255TestLeaderSeries())
	original := append([]domain.Bar(nil), bars...)
	strategy := &KRAClassicC255{}
	first := strategy.Evaluate(bars, "SOLUSDT")
	second := strategy.Evaluate(bars, "SOLUSDT")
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
