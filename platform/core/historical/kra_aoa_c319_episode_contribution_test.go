package historical

import (
	"math"
	"testing"
	"time"
)

func krac319Ep(id string, start time.Time, dur time.Duration, pnl float64) KRAAOAC319Episode {
	return KRAAOAC319Episode{EpisodeID: id, Start: start, End: start.Add(dur), NetPnL: pnl, Currency: "USD"}
}

func TestKRAAOAC319BucketBoundaries(t *testing.T) {
	start := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)
	episodes := []KRAAOAC319Episode{
		krac319Ep("m0", start, 0, 1),
		krac319Ep("m5", start, 5*time.Minute, 1),
		krac319Ep("m30", start, 30*time.Minute, 1),
		krac319Ep("h2", start, 2*time.Hour, 1),
		krac319Ep("h24", start, 24*time.Hour, 1),
	}
	report := KRAAOAC319Analyze(episodes, 1)
	if report.Status != KRAAOAC319StatusOK {
		t.Fatalf("expected OK, got %s", report.Status)
	}
	want := []string{"m0", "m5", "m30", "h2", "h24"}
	for i, label := range []string{"[0,5m)", "[5m,30m)", "[30m,2h)", "[2h,24h)", "[24h,inf)"} {
		if report.Buckets[i].Label != label || len(report.Buckets[i].EpisodeIDs) != 1 || report.Buckets[i].EpisodeIDs[0] != want[i] {
			t.Fatalf("bucket %s wrong: %+v", label, report.Buckets[i])
		}
	}
}

func TestKRAAOAC319ConcentrationAndTail(t *testing.T) {
	start := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)
	episodes := []KRAAOAC319Episode{
		krac319Ep("small1", start, time.Minute, 1),
		krac319Ep("small2", start, time.Minute, 1),
		krac319Ep("small3", start, time.Minute, 1),
		krac319Ep("bigwin", start, 2*time.Hour, 10),
		krac319Ep("bigloss", start, 24*time.Hour, -8),
		krac319Ep("smallloss", start, 10*time.Minute, -1),
	}
	report := KRAAOAC319Analyze(episodes, 1)
	if report.Status != KRAAOAC319StatusOK {
		t.Fatalf("expected OK, got %s", report.Status)
	}
	short := report.Buckets[0]
	if short.ClosedCount != 3 || short.NetPnL != 3 || short.Mean != 1 || short.Median != 1 || short.PositiveTotal != 3 || short.NegativeTotal != 0 {
		t.Fatalf("unexpected short bucket: %+v", short)
	}
	mid := report.Buckets[3]
	if mid.ClosedCount != 1 || mid.NetPnL != 10 || mid.TopKPositive != 10 || mid.NetExcludingTopK != 0 || !mid.HasNetShare || mid.NetShare != 1 {
		t.Fatalf("unexpected 2h bucket: %+v", mid)
	}
	long := report.Buckets[4]
	if long.ClosedCount != 1 || long.NetPnL != -8 || !long.HasLoss || long.MaxLoss != -8 || long.HasNetShare || long.HasPositiveShare {
		t.Fatalf("unexpected 24h tail bucket: %+v", long)
	}
}

func TestKRAAOAC319ZeroAndNegativeNetShare(t *testing.T) {
	start := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, pnl := range []float64{-2, -3} {
		report := KRAAOAC319Analyze([]KRAAOAC319Episode{
			krac319Ep("a", start, time.Minute, 2),
			krac319Ep("b", start, time.Minute, pnl),
		}, 1)
		if report.Status != KRAAOAC319StatusOK {
			t.Fatalf("expected OK, got %s", report.Status)
		}
		b := report.Buckets[0]
		if b.HasNetShare {
			t.Fatalf("net %v must not expose a positive net-share meaning: %+v", b.NetPnL, b)
		}
		if !b.HasPositiveShare || b.TopKPositiveShare != 1 {
			t.Fatalf("positive concentration should remain descriptive: %+v", b)
		}
	}
}

func TestKRAAOAC319OpenLeftMissingAndMixedCurrency(t *testing.T) {
	start := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)
	open := krac319Ep("open", start, time.Minute, 1)
	open.Open = true
	left := krac319Ep("left", start, time.Minute, 1)
	left.LeftCensored = true
	missing := krac319Ep("missing", start, time.Minute, math.NaN())
	report := KRAAOAC319Analyze([]KRAAOAC319Episode{open, left, missing, krac319Ep("ok", start, time.Minute, 1)}, 1)
	if report.Status != KRAAOAC319StatusPartial {
		t.Fatalf("expected PARTIAL, got %s", report.Status)
	}
	if len(report.OpenIDs) != 1 || report.OpenIDs[0] != "open" || len(report.LeftCensoredIDs) != 1 || len(report.MissingIDs) != 1 {
		t.Fatalf("separate status lists wrong: %+v", report)
	}
	if report.Buckets[0].ClosedCount != 1 || report.TotalClosed != 1 {
		t.Fatalf("only closed episode should be counted: %+v", report)
	}
	other := krac319Ep("other", start, time.Minute, 1)
	other.Currency = "EUR"
	conflict := KRAAOAC319Analyze([]KRAAOAC319Episode{krac319Ep("usd", start, time.Minute, 1), other}, 1)
	if conflict.Status != KRAAOAC319StatusConflict {
		t.Fatalf("mixed currency must be CONFLICT, got %s", conflict.Status)
	}
	empty := KRAAOAC319Analyze(nil, 1)
	if empty.Status != KRAAOAC319StatusUnknown {
		t.Fatalf("empty input must be UNKNOWN, got %s", empty.Status)
	}
}
