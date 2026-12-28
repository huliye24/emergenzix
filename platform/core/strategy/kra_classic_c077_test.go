package strategy

import (
	"math"
	"testing"
	"time"
)

func KRAC077floatEquals(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestKRAC077ComputeLiquidity(t *testing.T) {
	records := []KRAC077MarketDataRecord{
		// Weekdays
		KRAC077MarketDataRecord{Timestamp: time.Date(2026, time.September, 7, 12, 0, 0, 0, time.UTC), Volume: 100, Spread: 1.0, Fee: 0.1},  // Mon
		KRAC077MarketDataRecord{Timestamp: time.Date(2026, time.September, 9, 12, 0, 0, 0, time.UTC), Volume: 200, Spread: 1.2, Fee: 0.2},  // Wed
		KRAC077MarketDataRecord{Timestamp: time.Date(2026, time.September, 11, 12, 0, 0, 0, time.UTC), Volume: 300, Spread: 1.4, Fee: 0.3}, // Fri
		// Weekends
		KRAC077MarketDataRecord{Timestamp: time.Date(2026, time.September, 12, 12, 0, 0, 0, time.UTC), Volume: 400, Spread: 2.0, Fee: 0.5}, // Sat
		KRAC077MarketDataRecord{Timestamp: time.Date(2026, time.September, 13, 12, 0, 0, 0, time.UTC), Volume: 500, Spread: 2.2, Fee: 0.6}, // Sun
		KRAC077MarketDataRecord{Timestamp: time.Date(2026, time.September, 19, 12, 0, 0, 0, time.UTC), Volume: 600, Spread: 2.4, Fee: 0.7}, // Next Sat
	}

	metrics := KRAC077ComputeLiquidity(records)

	const tol = 1e-9
	// Expected averages
	expWeekdayVol := (100 + 200 + 300) / 3.0
	expWeekdaySpd := (1.0 + 1.2 + 1.4) / 3.0
	expWeekdayFee := (0.1 + 0.2 + 0.3) / 3.0
	expWeekendVol := (400 + 500 + 600) / 3.0
	expWeekendSpd := (2.0 + 2.2 + 2.4) / 3.0
	expWeekendFee := (0.5 + 0.6 + 0.7) / 3.0

	if !KRAC077floatEquals(metrics.AvgVolumeWeekday, expWeekdayVol, tol) {
		t.Fatalf("weekday volume expected %v got %v", expWeekdayVol, metrics.AvgVolumeWeekday)
	}
	if !KRAC077floatEquals(metrics.AvgSpreadWeekday, expWeekdaySpd, tol) {
		t.Fatalf("weekday spread expected %v got %v", expWeekdaySpd, metrics.AvgSpreadWeekday)
	}
	if !KRAC077floatEquals(metrics.AvgFeeWeekday, expWeekdayFee, tol) {
		t.Fatalf("weekday fee expected %v got %v", expWeekdayFee, metrics.AvgFeeWeekday)
	}

	if !KRAC077floatEquals(metrics.AvgVolumeWeekend, expWeekendVol, tol) {
		t.Fatalf("weekend volume expected %v got %v", expWeekendVol, metrics.AvgVolumeWeekend)
	}
	if !KRAC077floatEquals(metrics.AvgSpreadWeekend, expWeekendSpd, tol) {
		t.Fatalf("weekend spread expected %v got %v", expWeekendSpd, metrics.AvgSpreadWeekend)
	}
	if !KRAC077floatEquals(metrics.AvgFeeWeekend, expWeekendFee, tol) {
		t.Fatalf("weekend fee expected %v got %v", expWeekendFee, metrics.AvgFeeWeekend)
	}
}

// Ensure zero values when no data is supplied.
func TestKRAC077ComputeLiquidityEmpty(t *testing.T) {
	metrics := KRAC077ComputeLiquidity(nil)
	if metrics != (KRAC077LiquidityMetrics{}) {
		t.Fatalf("expected zeroed metrics for nil input, got %+v", metrics)
	}
	metrics = KRAC077ComputeLiquidity([]KRAC077MarketDataRecord{})
	if metrics != (KRAC077LiquidityMetrics{}) {
		t.Fatalf("expected zeroed metrics for empty slice, got %+v", metrics)
	}
}
