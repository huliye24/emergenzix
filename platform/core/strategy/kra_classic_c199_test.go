package strategy

import (
	"testing"
	"time"
)

// helper to build price series.
func buildSeries(start time.Time, count int, interval time.Duration, prices []float64) []PriceBar {
	bars := make([]PriceBar, 0, count)
	for i := 0; i < count; i++ {
		bars = append(bars, PriceBar{Time: start.Add(time.Duration(i) * interval), Price: prices[i]})
	}
	return bars
}

func TestCheckExit_PriceBeforeTime(t *testing.T) {
	entry := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	series := buildSeries(entry, 5, time.Minute, []float64{100, 99, 98, 97, 96})
	res := CheckExit(100, entry, 97, 10*time.Minute, series)
	if res.Reason != "price" || res.Price != 97 {
		t.Fatalf("expected price exit, got %v at price %v", res.Reason, res.Price)
	}
}

func TestCheckExit_TimeBeforePrice(t *testing.T) {
	entry := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	series := buildSeries(entry, 5, time.Minute, []float64{100, 100.5, 101, 101.5, 102})
	res := CheckExit(100, entry, 90, 2*time.Minute, series)
	if res.Reason != "time" {
		t.Fatalf("expected time exit, got %v", res.Reason)
	}
}

func TestCheckExit_TieAtTrigger(t *testing.T) {
	entry := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	series := buildSeries(entry, 3, time.Minute, []float64{100, 90, 110})
	// price drops at 2 minutes, duration 2 minutes
	res := CheckExit(100, entry, 90, 2*time.Minute, series)
	if res.Reason != "price" {
		t.Fatalf("expected price exit on tie, got %v", res.Reason)
	}
}

func TestCheckExit_NoExitInSeries(t *testing.T) {
	entry := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	series := buildSeries(entry, 2, time.Minute, []float64{100, 101})
	res := CheckExit(100, entry, 90, 30*time.Minute, series)
	if res.Reason != "time" {
		t.Fatalf("expected time exit, got %v", res.Reason)
	}
}
