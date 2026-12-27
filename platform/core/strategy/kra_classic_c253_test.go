package strategy

import (
	"math"
	"reflect"
	"sort"
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

func kraC253TestBars(series map[string][]float64) []domain.Bar {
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

func kraC253TestMembers() map[string][]string {
	return map[string][]string{
		"L1":  {"ETHUSDT", "SOLUSDT"},
		"PAY": {"XRPUSDT", "LTCUSDT"},
	}
}

func kraC253TestSeries() map[string][]float64 {
	return map[string][]float64{
		"ETHUSDT": {100, 115, 130}, // +30%
		"SOLUSDT": {100, 105, 110}, // +10% -> L1 average +20%
		"XRPUSDT": {100, 101, 102}, // +2%
		"LTCUSDT": {100, 100, 100}, // 0%  -> PAY average +1%
	}
}

func TestKRA567KRAClassicC253TopSectorMemberReturnsLong(t *testing.T) {
	strategy := &KRAClassicC253{SectorMembers: kraC253TestMembers()}
	decision := strategy.Evaluate(kraC253TestBars(kraC253TestSeries()), "SOLUSDT")
	if decision == nil {
		t.Fatal("expected a sector-strength decision, got nil")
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
	if decision.Reason != "C253 SectorStrengthLeader" {
		t.Fatalf("reason = %q", decision.Reason)
	}
}

func TestKRA567KRAClassicC253NonTopSectorReturnsNil(t *testing.T) {
	strategy := &KRAClassicC253{SectorMembers: kraC253TestMembers()}
	if got := strategy.Evaluate(kraC253TestBars(kraC253TestSeries()), "XRPUSDT"); got != nil {
		t.Fatalf("expected nil for a member of a weaker sector, got %+v", got)
	}
}

func TestKRA567KRAClassicC253SectorTieReturnsNil(t *testing.T) {
	series := map[string][]float64{
		"ETHUSDT": {100, 115, 130}, // +30%
		"SOLUSDT": {100, 105, 110}, // +10% -> L1 +20%
		"XRPUSDT": {100, 120, 140}, // +40%
		"LTCUSDT": {100, 100, 100}, // 0%  -> PAY +20%
	}
	strategy := &KRAClassicC253{SectorMembers: kraC253TestMembers()}
	if got := strategy.Evaluate(kraC253TestBars(series), "SOLUSDT"); got != nil {
		t.Fatalf("expected nil for tied sectors, got %+v", got)
	}
}

func TestKRA567KRAClassicC253MembershipMustBeSupplied(t *testing.T) {
	bars := kraC253TestBars(kraC253TestSeries())
	if got := (&KRAClassicC253{}).Evaluate(bars, "SOLUSDT"); got != nil {
		t.Fatalf("expected nil without frozen membership, got %+v", got)
	}
	// Instrument absent from the frozen membership.
	strategy := &KRAClassicC253{SectorMembers: kraC253TestMembers()}
	if got := strategy.Evaluate(bars, "DOGEUSDT"); got != nil {
		t.Fatalf("expected nil for unknown instrument, got %+v", got)
	}
	// A member classified into two sectors is ambiguous -> HOLD/nil.
	ambiguous := &KRAClassicC253{SectorMembers: map[string][]string{
		"L1":  {"ETHUSDT", "SOLUSDT"},
		"PAY": {"SOLUSDT", "XRPUSDT"},
	}}
	if got := ambiguous.Evaluate(bars, "SOLUSDT"); got != nil {
		t.Fatalf("expected nil for ambiguous classification, got %+v", got)
	}
	// Only one sector cannot be ranked.
	single := &KRAClassicC253{SectorMembers: map[string][]string{
		"L1": {"ETHUSDT", "SOLUSDT"},
	}}
	if got := single.Evaluate(bars, "SOLUSDT"); got != nil {
		t.Fatalf("expected nil with a single sector, got %+v", got)
	}
	// A sector with one member is weak evidence -> nil.
	thin := &KRAClassicC253{SectorMembers: map[string][]string{
		"L1":  {"ETHUSDT", "SOLUSDT"},
		"PAY": {"XRPUSDT"},
	}}
	if got := thin.Evaluate(bars, "SOLUSDT"); got != nil {
		t.Fatalf("expected nil for a one-member sector, got %+v", got)
	}
}

func TestKRA567KRAClassicC253MissingMemberBarsReturnsNil(t *testing.T) {
	series := kraC253TestSeries()
	delete(series, "LTCUSDT")
	strategy := &KRAClassicC253{SectorMembers: kraC253TestMembers()}
	if got := strategy.Evaluate(kraC253TestBars(series), "SOLUSDT"); got != nil {
		t.Fatalf("expected nil with missing member history, got %+v", got)
	}
}

func TestKRA567KRAClassicC253InsufficientOrUnalignedReturnsNil(t *testing.T) {
	strategy := &KRAClassicC253{SectorMembers: kraC253TestMembers()}
	short := map[string][]float64{
		"ETHUSDT": {100, 130},
		"SOLUSDT": {100, 110},
		"XRPUSDT": {100, 102},
		"LTCUSDT": {100, 100},
	}
	if got := strategy.Evaluate(kraC253TestBars(short), "SOLUSDT"); got != nil {
		t.Fatalf("expected nil for two-bar series, got %+v", got)
	}
	if got := strategy.Evaluate(kraC253TestBars(kraC253TestSeries()), ""); got != nil {
		t.Fatalf("expected nil for empty instrument, got %+v", got)
	}
	bars := kraC253TestBars(kraC253TestSeries())
	for i := range bars {
		if bars[i].Instrument == "XRPUSDT" && bars[i].CloseTime == 2*3_600_000-1 {
			bars[i].CloseTime += 1
		}
	}
	if got := strategy.Evaluate(bars, "SOLUSDT"); got != nil {
		t.Fatalf("expected nil for misaligned CloseTime grid, got %+v", got)
	}
}

func TestKRA567KRAClassicC253InvalidEvidenceReturnsNil(t *testing.T) {
	cases := []struct {
		name   string
		mutate func([]domain.Bar)
	}{
		{"nan close", func(b []domain.Bar) { b[0].Close = math.NaN() }},
		{"inf low", func(b []domain.Bar) { b[1].Low = math.Inf(-1) }},
		{"high below low", func(b []domain.Bar) { b[0].High = 1 }},
		{"zero volume", func(b []domain.Bar) { b[2].Volume = 0 }},
		{"open after close", func(b []domain.Bar) { b[0].OpenTime = b[0].CloseTime }},
		{"unsorted series", func(b []domain.Bar) {
			for i := range b {
				if b[i].Instrument == "ETHUSDT" {
					b[0], b[2] = b[2], b[0]
					return
				}
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bars := kraC253TestBars(kraC253TestSeries())
			tc.mutate(bars)
			strategy := &KRAClassicC253{SectorMembers: kraC253TestMembers()}
			if got := strategy.Evaluate(bars, "SOLUSDT"); got != nil {
				t.Fatalf("expected nil, got %+v", got)
			}
		})
	}
}

func TestKRA567KRAClassicC253DeterministicAndInputUnchanged(t *testing.T) {
	bars := kraC253TestBars(kraC253TestSeries())
	original := append([]domain.Bar(nil), bars...)
	strategy := &KRAClassicC253{SectorMembers: kraC253TestMembers()}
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
