package risk

import (
	"math"
	"testing"
	"time"
)

func vantaDay(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }

func TestVantaPaperMetricsReferencePath(t *testing.T) {
	pts := []VantaEquityPoint{{vantaDay(1), 120}, {vantaDay(2), 90}, {vantaDay(3), 108}}
	res, err := VantaPaperMetrics(100, pts, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !res.CumulativeValid || math.Abs(res.CumulativeReturn-0.08) > 1e-12 {
		t.Fatalf("cumulative wrong: %+v", res)
	}
	if !res.MaxDrawdownValid || math.Abs(res.MaxDrawdown-0.25) > 1e-12 || !res.PeakDate.Equal(vantaDay(1)) || !res.TroughDate.Equal(vantaDay(2)) {
		t.Fatalf("drawdown wrong: %+v", res)
	}
	if !res.VolatilityValid || !res.SharpeValid || res.AnnualizationDays != 365 || res.RiskFreeRate != 0 {
		t.Fatalf("ratios/units wrong: %+v", res)
	}
	if res.ReturnUnit != "fraction" || res.SharpeUnit == "" || res.Differences == "" {
		t.Fatalf("units/differences missing: %+v", res)
	}
	if pts[0].Equity != 120 || pts[2].Equity != 108 {
		t.Fatal("input mutated")
	}
}

func TestVantaPaperMetricsFlatAndLoss(t *testing.T) {
	flat, err := VantaPaperMetrics(100, []VantaEquityPoint{{vantaDay(1), 100}, {vantaDay(2), 100}, {vantaDay(3), 100}}, 2)
	if err != nil || flat.CumulativeReturn != 0 || flat.MaxDrawdown != 0 || flat.SharpeValid || flat.DailyLogVolatility != 0 {
		t.Fatalf("flat/zero-variance wrong: %+v err=%v", flat, err)
	}
	loss, err := VantaPaperMetrics(100, []VantaEquityPoint{{vantaDay(1), 90}, {vantaDay(2), 80}}, 2)
	if err != nil || math.Abs(loss.CumulativeReturn-(-0.2)) > 1e-12 || math.Abs(loss.MaxDrawdown-0.2) > 1e-12 {
		t.Fatalf("sustained loss wrong: %+v err=%v", loss, err)
	}
}

func TestVantaPaperMetricsMissingDaysAndInsufficientSample(t *testing.T) {
	pts := []VantaEquityPoint{{vantaDay(1), 105}, {vantaDay(3), 110}}
	res, err := VantaPaperMetrics(100, pts, 3)
	if err != nil {
		t.Fatal(err)
	}
	if res.VolatilityValid || res.SharpeValid {
		t.Fatalf("insufficient valid days must invalidate ratios: %+v", res)
	}
}

func TestVantaPaperMetricsRejectsInvalidEvidence(t *testing.T) {
	cases := []struct {
		name  string
		start float64
		pts   []VantaEquityPoint
		min   int
	}{
		{"empty", 100, nil, 2},
		{"zero-start", 0, []VantaEquityPoint{{vantaDay(1), 100}}, 1},
		{"nan-equity", 100, []VantaEquityPoint{{vantaDay(1), math.NaN()}}, 1},
		{"negative-equity", 100, []VantaEquityPoint{{vantaDay(1), -1}}, 1},
		{"duplicate-day", 100, []VantaEquityPoint{{vantaDay(1), 101}, {vantaDay(1), 102}}, 1},
		{"out-of-order", 100, []VantaEquityPoint{{vantaDay(2), 101}, {vantaDay(1), 102}}, 1},
		{"zero-min-days", 100, []VantaEquityPoint{{vantaDay(1), 101}}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := VantaPaperMetrics(tc.start, tc.pts, tc.min); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}
}

func ExampleVantaPaperMetrics() {
	days := []time.Time{
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC),
	}
	pts := []VantaEquityPoint{{days[0], 120}, {days[1], 90}, {days[2], 108}}
	res, _ := VantaPaperMetrics(100, pts, 2)
	_ = res.CumulativeReturn
}
