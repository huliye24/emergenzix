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

// VantaPaperMetrics computes offline Vanta-style metrics from one simulated
// account's initial equity and UTC-day end net equity series. Inputs are not
// mutated and no fees are deducted again.
func VantaPaperMetrics(startEquity float64, points []VantaEquityPoint, minValidDays int) (VantaMetrics, error) {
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
	cumulative := points[len(points)-1].Equity/startEquity - 1
	if !vantaFinite(cumulative) {
		return out, errors.New("cumulative return overflow")
	}
	out.CumulativeReturn = cumulative
	out.CumulativeValid = true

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
		r := math.Log(p.Equity / prev)
		if !vantaFinite(r) {
			return out, errors.New("log return overflow")
		}
		returns = append(returns, r)
		prev = p.Equity
	}
	out.ValidDays = len(returns)
	if len(returns) >= 2 {
		mean := 0.0
		for _, r := range returns {
			mean += r
		}
		mean /= float64(len(returns))
		variance := 0.0
		for _, r := range returns {
			d := r - mean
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
