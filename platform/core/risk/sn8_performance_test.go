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

func TestVantaPaperMetricsV2Coverage(t *testing.T) {
	in := VantaMetricsV2Input{StartEquity: 100, FirstDay: vantaDay(1), LastDay: vantaDay(3), Points: []VantaEquityPoint{{vantaDay(1), 120}, {vantaDay(2), 90}, {vantaDay(3), 108}}, MinValidDays: 2, NetOfFees: true}
	r, e := VantaPaperMetricsV2(in)
	if e != nil || !r.CompleteDailyCoverage || r.ValidDays != 3 || r.Coverage != 1 || !r.SharpeValid || math.Abs(r.CumulativeReturn-.08) > 1e-12 || math.Abs(r.MaxDrawdown-.25) > 1e-12 {
		t.Fatal(r, e)
	}
	in.Points = []VantaEquityPoint{{vantaDay(1), 120}, {vantaDay(3), 90}}
	r, e = VantaPaperMetricsV2(in)
	if e != nil || r.MissingDays != 1 || r.ObservedDailyReturns != 1 || r.ValidDays != 1 || r.VolatilityValid || r.SharpeValid || !r.CumulativeValid || math.Abs(r.MaxDrawdown-.25) > 1e-12 {
		t.Fatal(r, e)
	}
	in.Points = []VantaEquityPoint{{vantaDay(2), 90}}
	r, e = VantaPaperMetricsV2(in)
	if e != nil || r.ObservedDailyReturns != 0 || r.CumulativeValid || r.CompleteDailyCoverage {
		t.Fatal(r, e)
	}
	in.Points = nil
	r, e = VantaPaperMetricsV2(in)
	if e != nil || r.Coverage != 0 || r.ExpectedDays != 3 || r.MaxDrawdownValid {
		t.Fatal(r, e)
	}
	in.Points = []VantaEquityPoint{{vantaDay(1), 100}, {vantaDay(2), 100}, {vantaDay(3), 100}}
	r, e = VantaPaperMetricsV2(in)
	if e != nil || r.SharpeValid || r.DailyLogVolatility != 0 {
		t.Fatal(r, e)
	}
	in.Points = []VantaEquityPoint{{vantaDay(1), 95}, {vantaDay(2), 90}, {vantaDay(3), 80}}
	r, e = VantaPaperMetricsV2(in)
	if e != nil || math.Abs(r.CumulativeReturn+.2) > 1e-12 || math.Abs(r.MaxDrawdown-.2) > 1e-12 {
		t.Fatal(r, e)
	}
	for _, p := range [][]VantaEquityPoint{{{vantaDay(1), 100}, {vantaDay(1), 99}}, {{vantaDay(2), 100}, {vantaDay(1), 99}}, {{vantaDay(1).Add(time.Hour), 100}}, {{vantaDay(1), math.NaN()}}} {
		in.Points = p
		if _, e := VantaPaperMetricsV2(in); e == nil {
			t.Fatal("invalid date or equity accepted", p)
		}
	}
	in.Points = []VantaEquityPoint{{vantaDay(1), 100}}
	in.StartEquity = 0
	if _, e := VantaPaperMetricsV2(in); e == nil {
		t.Fatal("invalid start")
	}
	in.StartEquity = 100
	in.NetOfFees = false
	if _, e := VantaPaperMetricsV2(in); e == nil {
		t.Fatal("gross evidence accepted")
	}
}

func TestVantaPaperMetricsV2ExtremeFiniteLogRatio(t *testing.T) {
	in := VantaMetricsV2Input{StartEquity: 1, FirstDay: vantaDay(1), LastDay: vantaDay(3), Points: []VantaEquityPoint{{vantaDay(1), math.SmallestNonzeroFloat64}, {vantaDay(2), math.MaxFloat64}, {vantaDay(3), 1}}, MinValidDays: 2, NetOfFees: true}
	r, e := VantaPaperMetricsV2(in)
	if e != nil || !r.VolatilityValid || !r.CumulativeValid || !r.MaxDrawdownValid || !vantaFinite(r.DailyLogVolatility) || r.DailyLogVolatility <= 0 || r.CumulativeReturn != 0 {
		t.Fatal("finite log differences must survive", r, e)
	}
}

func TestVantaPaperMetricsV2ConstantNonzeroLogReturns(t *testing.T) {
	points := make([]VantaEquityPoint, 32)
	for i := range points {
		points[i] = VantaEquityPoint{vantaDay(i + 1), math.Ldexp(1, i+1)}
	}
	in := VantaMetricsV2Input{StartEquity: 1, FirstDay: vantaDay(1), LastDay: vantaDay(32), Points: points, MinValidDays: 2, NetOfFees: true}
	r, e := VantaPaperMetricsV2(in)
	if e != nil || !r.VolatilityValid || r.DailyLogVolatility != 0 || r.SharpeValid {
		t.Fatal("constant nonzero returns have exact zero variance", r, e)
	}
}

func TestVantaPaperMetricsV2MissingTerminalExtremeCoverage(t *testing.T) {
	in := VantaMetricsV2Input{StartEquity: math.SmallestNonzeroFloat64, FirstDay: vantaDay(1), LastDay: vantaDay(2), Points: []VantaEquityPoint{{vantaDay(1), math.MaxFloat64}}, MinValidDays: 2, NetOfFees: true}
	r, e := VantaPaperMetricsV2(in)
	if e != nil || r.CumulativeValid || !r.MaxDrawdownValid || r.MissingDays != 1 || r.ObservedDays != 1 || r.Coverage != .5 || r.SharpeValid {
		t.Fatal("missing terminal must retain valid observed coverage", r, e)
	}
}
