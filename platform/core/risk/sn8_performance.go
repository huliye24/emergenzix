package risk

import (
	"errors"
	"math"
	"time"
)

const (
	VantaAnnualizationDays = 365
	VantaRiskFreeRate      = 0.0

	VantaReturnUnit     = "fraction"
	VantaDrawdownUnit   = "fraction"
	VantaVolatilityUnit = "daily_log_return_sample_stddev"
	VantaSharpeUnit     = "annualized_ratio_365_zero_rf"

	// VantaMetricDifferences records the intentional differences from the
	// upstream Vanta metrics implementation: no trade-weighted returns, no
	// statistical-confidence weighting, simple sample standard deviation and a
	// fixed 365-calendar-day annualization with zero risk-free rate.
	VantaMetricDifferences = "upstream weighted/confidence rules are not reproduced; independent sample statistics and fixed 365-day annualization are used"
)

type VantaEquityPoint struct {
	Date   time.Time
	Equity float64
}

type VantaMetrics struct {
	CumulativeReturn   float64
	CumulativeValid    bool
	MaxDrawdown        float64
	MaxDrawdownValid   bool
	PeakDate           time.Time
	TroughDate         time.Time
	DailyLogVolatility float64
	VolatilityValid    bool
	AnnualizedSharpe   float64
	SharpeValid        bool
	ValidDays          int
	MinValidDays       int
	AnnualizationDays  int
	RiskFreeRate       float64
	ReturnUnit         string
	DrawdownUnit       string
	VolatilityUnit     string
	SharpeUnit         string
	Differences        string
}

func vantaFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// VantaPaperMetrics computes legacy offline Vanta-style metrics from one simulated
// account's initial equity and UTC-day end net equity series. Use V2 to verify
// coverage; the legacy function treats adjacent observations as daily. Inputs are not
// mutated and no fees are deducted again.
func VantaPaperMetrics(startEquity float64, points []VantaEquityPoint, minValidDays int) (VantaMetrics, error) {
	return vantaMetricsWithLog(startEquity, points, minValidDays, false, true)
}

// vantaLogRatioV2 avoids overflow/underflow of the intermediate quotient;
// use Log1p near unity, and exponent decomposition for extreme magnitudes
// (including positive subnormals).
func vantaLogRatioV2(a, b float64) float64 {
	r := a / b
	if r >= 0.5 && r <= 2 {
		return math.Log1p((a - b) / b)
	}
	ma, ea := math.Frexp(a)
	mb, eb := math.Frexp(b)
	return math.Log(ma) - math.Log(mb) + float64(ea-eb)*math.Ln2
}

func vantaMetricsWithLog(startEquity float64, points []VantaEquityPoint, minValidDays int, stable, terminalObserved bool) (VantaMetrics, error) {
	out := VantaMetrics{
		MinValidDays:      minValidDays,
		AnnualizationDays: VantaAnnualizationDays,
		RiskFreeRate:      VantaRiskFreeRate,
		ReturnUnit:        VantaReturnUnit,
		DrawdownUnit:      VantaDrawdownUnit,
		VolatilityUnit:    VantaVolatilityUnit,
		SharpeUnit:        VantaSharpeUnit,
		Differences:       VantaMetricDifferences,
	}
	if !vantaFinite(startEquity) || startEquity <= 0 || minValidDays <= 0 || len(points) == 0 || len(points) > 1_000_000 {
		return out, errors.New("invalid initial equity, minimum days or point count")
	}
	dates := make([]time.Time, len(points))
	for i, p := range points {
		if !vantaFinite(p.Equity) || p.Equity <= 0 || p.Date.IsZero() {
			return out, errors.New("invalid equity or date")
		}
		d := p.Date.UTC().Truncate(24 * time.Hour)
		if i > 0 && !d.After(dates[i-1]) {
			return out, errors.New("dates must be strictly increasing UTC days without duplicates")
		}
		dates[i] = d
	}
	// V2 must not evaluate a partial endpoint as a full-window cumulative
	// return. Coverage and observed drawdown remain meaningful if that
	// unobserved terminal makes cumulative return UNKNOWN.
	if terminalObserved {
		cumulative := points[len(points)-1].Equity/startEquity - 1
		if !vantaFinite(cumulative) {
			return out, errors.New("cumulative return overflow")
		}
		out.CumulativeReturn = cumulative
		out.CumulativeValid = true
	}

	peak := startEquity
	var peakDate time.Time
	maxDD := 0.0
	var maxPeakDate, maxTroughDate time.Time
	for i, p := range points {
		if p.Equity > peak {
			peak = p.Equity
			peakDate = dates[i]
		}
		dd := (peak - p.Equity) / peak
		if !vantaFinite(dd) || dd < 0 {
			return out, errors.New("invalid drawdown arithmetic")
		}
		if dd > maxDD {
			maxDD = dd
			maxPeakDate = peakDate
			maxTroughDate = dates[i]
		}
	}
	out.MaxDrawdown = maxDD
	out.MaxDrawdownValid = true
	out.PeakDate = maxPeakDate
	out.TroughDate = maxTroughDate

	prev := startEquity
	returns := make([]float64, 0, len(points))
	for _, p := range points {
		var r float64
		if stable {
			r = vantaLogRatioV2(p.Equity, prev)
		} else {
			r = math.Log(p.Equity / prev)
		}
		if !vantaFinite(r) {
			return out, errors.New("log return overflow")
		}
		returns = append(returns, r)
		prev = p.Equity
	}
	out.ValidDays = len(returns)
	if len(returns) >= 2 {
		// Center V2 around the first observed log return. Equal nonzero
		// returns then produce exactly zero deviations, even where repeated
		// summation of the nonzero return would round the computed mean.
		anchor := 0.0
		if stable {
			anchor = returns[0]
		}
		offset := 0.0
		for _, r := range returns {
			offset += r - anchor
		}
		offset /= float64(len(returns))
		mean := offset + anchor
		variance := 0.0
		for _, r := range returns {
			d := (r - anchor) - offset
			variance += d * d
		}
		variance /= float64(len(returns) - 1)
		std := math.Sqrt(variance)
		if !vantaFinite(std) || !vantaFinite(mean) {
			return out, errors.New("volatility arithmetic overflow")
		}
		out.DailyLogVolatility = std
		out.VolatilityValid = len(returns) >= minValidDays
		if out.VolatilityValid && std > 0 {
			sharpe := (mean - VantaRiskFreeRate) / std * math.Sqrt(float64(VantaAnnualizationDays))
			if !vantaFinite(sharpe) {
				return out, errors.New("sharpe arithmetic overflow")
			}
			out.AnnualizedSharpe = sharpe
			out.SharpeValid = true
		}
	}
	return out, nil
}

// VantaMetricsV2Input uses UTC calendar-day labels at midnight for each
// observed day-END net equity. StartEquity is the opening equity of FirstDay,
// not the previous arbitrary observed point. FirstDay and LastDay are the
// inclusive frozen evaluation window, including unobserved days.
type VantaMetricsV2Input struct {
	StartEquity       float64
	FirstDay, LastDay time.Time
	Points            []VantaEquityPoint
	MinValidDays      int
	NetOfFees         bool
}

// Version from original #1132's pinned vali_objects/utils/metrics.py;
// independently implemented statistics, no upstream code copied.
const VantaMetricsUpstreamRevision = "afe9855430a86f01e4eebd644aa5e943bba1e67a"

type VantaMetricsV2 struct {
	VantaMetrics
	ExpectedDays, ObservedDays, MissingDays, ObservedDailyReturns int
	Coverage                                                      float64
	CompleteDailyCoverage                                         bool
	NetOfFees                                                     bool
	UpstreamRevision                                              string
	LastObservedDay                                               time.Time
}

// VantaPaperMetricsV2 retains the existing observed path calculations and
// does not deduct fees again. Missing days invalidate full-window cumulative
// return if the terminal day is missing, and always invalidate volatility and
// annualized Sharpe. Observed max drawdown is only a lower bound on the true
// within-gap path drawdown. ValidDays counts actual adjacent daily returns,
// including the initial day only if observed.
func VantaPaperMetricsV2(in VantaMetricsV2Input) (VantaMetricsV2, error) {
	out := VantaMetricsV2{NetOfFees: in.NetOfFees, UpstreamRevision: VantaMetricsUpstreamRevision}
	validDay := func(d time.Time) bool {
		return !d.IsZero() && d.Location() == time.UTC && d.Year() >= 1970 && d.Year() <= 9999 && d.Hour() == 0 && d.Minute() == 0 && d.Second() == 0 && d.Nanosecond() == 0
	}
	if !in.NetOfFees || !vantaFinite(in.StartEquity) || in.StartEquity <= 0 || in.MinValidDays <= 0 ||
		!validDay(in.FirstDay) || !validDay(in.LastDay) || in.LastDay.Before(in.FirstDay) || len(in.Points) > 1000000 {
		return out, errors.New("invalid net-equity window")
	}
	span := (in.LastDay.Unix()-in.FirstDay.Unix())/86400 + 1
	if span <= 0 || span > 1000000 {
		return out, errors.New("invalid bounded daily window")
	}
	out.ExpectedDays = int(span)
	out.ObservedDays = len(in.Points)
	prev := in.FirstDay.AddDate(0, 0, -1)
	for _, p := range in.Points {
		if !validDay(p.Date) || p.Date.Before(in.FirstDay) || p.Date.After(in.LastDay) || !p.Date.After(prev) ||
			!vantaFinite(p.Equity) || p.Equity <= 0 {
			return VantaMetricsV2{}, errors.New("invalid daily net-equity evidence")
		}
		if p.Date.Unix()-prev.Unix() == 86400 {
			out.ObservedDailyReturns++
		}
		prev = p.Date
	}
	out.MissingDays = out.ExpectedDays - out.ObservedDays
	out.Coverage = float64(out.ObservedDays) / float64(out.ExpectedDays)
	out.CompleteDailyCoverage = out.MissingDays == 0
	if out.ObservedDays == 0 {
		out.VantaMetrics = VantaMetrics{MinValidDays: in.MinValidDays, AnnualizationDays: VantaAnnualizationDays, RiskFreeRate: VantaRiskFreeRate, ReturnUnit: VantaReturnUnit, DrawdownUnit: VantaDrawdownUnit, VolatilityUnit: VantaVolatilityUnit, SharpeUnit: VantaSharpeUnit, Differences: VantaMetricDifferences}
		return out, nil
	}
	out.LastObservedDay = prev
	m, err := vantaMetricsWithLog(in.StartEquity, in.Points, in.MinValidDays, true, prev.Equal(in.LastDay))
	if err != nil {
		return VantaMetricsV2{}, err
	}
	out.VantaMetrics = m
	out.ValidDays = out.ObservedDailyReturns
	if !out.CompleteDailyCoverage {
		out.VolatilityValid = false
		out.SharpeValid = false
		out.DailyLogVolatility = 0
		out.AnnualizedSharpe = 0
	}
	if !prev.Equal(in.LastDay) {
		out.CumulativeValid = false
		out.CumulativeReturn = 0
	}
	return out, nil
}
