package positionlab

import (
	"errors"
	"math"
)

type PerformanceMetrics struct {
	Observations       int     `json:"observations"`
	InitialEquity      float64 `json:"initial_equity"`
	FinalEquity        float64 `json:"final_equity"`
	NetReturn          float64 `json:"net_return"`
	MaxDrawdown        float64 `json:"max_drawdown"`
	DrawdownPeakMS     int64   `json:"drawdown_peak_ms"`
	DrawdownTroughMS   int64   `json:"drawdown_trough_ms"`
	WorstPeriodReturn  float64 `json:"worst_period_return"`
}

func CalculateMetrics(initialEquity float64, points []EquityPoint) (PerformanceMetrics, error) {
	out := PerformanceMetrics{InitialEquity: initialEquity}
	if !finite(initialEquity) || initialEquity <= 0 || len(points) == 0 {
		return out, errors.New("positive initial equity and at least one equity point are required")
	}
	peak := initialEquity
	var peakAt int64
	prev := initialEquity
	worst := 0.0
	maxDD := 0.0
	var maxPeakAt, troughAt int64
	for i, p := range points {
		if p.TimestampMS <= 0 || !finite(p.Equity) || p.Equity <= 0 {
			return out, errors.New("equity points require positive timestamps and finite positive equity")
		}
		if i > 0 && p.TimestampMS <= points[i-1].TimestampMS {
			return out, errors.New("equity timestamps must be strictly increasing")
		}
		periodReturn := p.Equity/prev - 1
		if !finite(periodReturn) {
			return out, errors.New("period return is non-finite")
		}
		if periodReturn < worst {
			worst = periodReturn
		}
		if p.Equity > peak {
			peak = p.Equity
			peakAt = p.TimestampMS
		}
		dd := (peak - p.Equity) / peak
		if dd > maxDD {
			maxDD = dd
			maxPeakAt = peakAt
			troughAt = p.TimestampMS
		}
		prev = p.Equity
	}
	final := points[len(points)-1].Equity
	out.Observations = len(points)
	out.FinalEquity = final
	out.NetReturn = final/initialEquity - 1
	out.MaxDrawdown = maxDD
	out.DrawdownPeakMS = maxPeakAt
	out.DrawdownTroughMS = troughAt
	out.WorstPeriodReturn = math.Min(worst, 0)
	return out, nil
}
