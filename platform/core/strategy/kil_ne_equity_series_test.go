package strategy

import (
	"math"
	"testing"
	"time"
)

func TestKILNE15KILNEExportSeriesTypical(t *testing.T) {
	t0 := time.Now().Add(-3 * time.Minute)
	t1 := t0.Add(1 * time.Minute)
	t2 := t1.Add(1 * time.Minute)
	in := []KILNE15KILNEEquityInput{{Timestamp: t0, Equity: 100, CostModel: "cm1"}, {Timestamp: t1, Equity: 90, CostModel: "cm1"}, {Timestamp: t2, Equity: 95, CostModel: "cm1"}}
	series, err := KILNE15KILNEExportSeries(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(series.Events) != 3 {
		t.Fatalf("expected 3 events got %d", len(series.Events))
	}
	want := []KILNE15KILNEEquityEvent{{Timestamp: t0, Equity: 100, CumReturn: 0, HighWater: 100, Drawdown: 0}, {Timestamp: t1, Equity: 90, CumReturn: -0.1, HighWater: 100, Drawdown: -10}, {Timestamp: t2, Equity: 95, CumReturn: -0.05, HighWater: 100, Drawdown: -5}}
	for i, exp := range want {
		got := series.Events[i]
		if !got.Timestamp.Equal(exp.Timestamp) || got.Equity != exp.Equity || math.Abs(got.CumReturn-exp.CumReturn) > 1e-9 || got.HighWater != exp.HighWater || got.Drawdown != exp.Drawdown {
			t.Fatalf("event %d mismatch\n  got: %+v\n  exp: %+v", i, got, exp)
		}
	}
}

func TestKILNE15KILNEExportSeriesMissingInterval(t *testing.T) {
	t0 := time.Now().Add(-10 * time.Minute)
	t1 := t0.Add(5 * time.Minute)
	t2 := t1.Add(7 * time.Minute)
	in := []KILNE15KILNEEquityInput{{Timestamp: t0, Equity: 100, CostModel: "cm1"}, {Timestamp: t1, Equity: 110, CostModel: "cm1"}, {Timestamp: t2, Equity: 105, CostModel: "cm1"}}
	if _, err := KILNE15KILNEExportSeries(in); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestKILNE15KILNEExportSeriesDuplicateTimestamp(t *testing.T) {
	t0 := time.Now().Add(-5 * time.Minute)
	in := []KILNE15KILNEEquityInput{{Timestamp: t0, Equity: 100, CostModel: "cm1"}, {Timestamp: t0, Equity: 110, CostModel: "cm1"}}
	if _, err := KILNE15KILNEExportSeries(in); err == nil {
		t.Fatalf("expected error for duplicate timestamp")
	}
}

func TestKILNE15KILNEExportSeriesNonFinite(t *testing.T) {
	t0 := time.Now().Add(-5 * time.Minute)
	in := []KILNE15KILNEEquityInput{{Timestamp: t0, Equity: 100, CostModel: "cm1"}, {Timestamp: t0.Add(time.Minute), Equity: math.NaN(), CostModel: "cm1"}}
	if _, err := KILNE15KILNEExportSeries(in); err == nil {
		t.Fatalf("expected error for NaN equity")
	}
}

func TestKILNE15KILNEExportSeriesEmpty(t *testing.T) {
	if _, err := KILNE15KILNEExportSeries(nil); err == nil {
		t.Fatalf("expected error for empty input")
	}
}

func TestKILNE15KILNEExportSeriesImmutability(t *testing.T) {
	t0 := time.Now().Add(-2 * time.Minute)
	in := []KILNE15KILNEEquityInput{{Timestamp: t0, Equity: 100, CostModel: "cm1"}, {Timestamp: t0.Add(time.Minute), Equity: 90, CostModel: "cm1"}}
	series, err := KILNE15KILNEExportSeries(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// mutate input slice
	in[1].Equity = 200
	if series.Events[1].Equity != 90 {
		t.Fatalf("series was mutated with input changes")
	}
}

func TestKILNE15KILNEExportSeriesHashStable(t *testing.T) {
	t0 := time.Now().Add(-1 * time.Minute)
	in := []KILNE15KILNEEquityInput{{Timestamp: t0, Equity: 100, CostModel: "cm1"}}
	s1, err := KILNE15KILNEExportSeries(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s2, err := KILNE15KILNEExportSeries(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s1.Hash != s2.Hash {
		t.Fatalf("hashes differ: %s vs %s", s1.Hash, s2.Hash)
	}
}
