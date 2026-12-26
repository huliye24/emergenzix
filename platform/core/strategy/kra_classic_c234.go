package strategy

import "math"

// FixedStopLoss implements a fixed price stop‑loss strategy.
// For a long position it stops when price falls below or equal to Threshold.
// For a short position it stops when price rises above or equal to Threshold.
// Side should be "long" or "short".
// It intentionally keeps the logic minimal and deterministic for unit tests.

type FixedStopLoss struct {
	Threshold float64
	Side      string
}

func (f FixedStopLoss) Apply(price float64) bool {
	switch f.Side {
	case "long":
		return price <= f.Threshold
	case "short":
		return price >= f.Threshold
	}
	return false
}

// VolatilityStopLoss implements a volatility‑based stop‑loss.
// The stop is set at EntryPrice ± Factor×StdDev(Historical). For long positions
// the stop is below entry; for short it is above.
// Historical is expected to contain recent price data.
// The struct is intentionally pure and side‑agnostic – the caller decides the
// desired stop direction via a positive or negative EntryPrice.

type VolatilityStopLoss struct {
	EntryPrice float64
	Factor     float64
	Historical []float64
}

// meanStddev returns the mean and unbiased standard deviation of a data slice.
func meanStddev(x []float64) (mean, std float64) {
	n := len(x)
	if n == 0 {
		return 0, 0
	}
	var sum float64
	for _, v := range x {
		sum += v
	}
	mean = sum / float64(n)
	var sqSum float64
	for _, v := range x {
		diff := v - mean
		sqSum += diff * diff
	}
	if n > 1 {
		std = math.Sqrt(sqSum / float64(n-1))
	}
	return
}

func (v VolatilityStopLoss) Apply(price float64) bool {
	if len(v.Historical) == 0 || v.Factor <= 0 {
		return false
	}
	_, std := meanStddev(v.Historical)
	if std == 0 {
		return false
	}
	// Assume long if EntryPrice positive, short if negative.
	if v.EntryPrice > 0 {
		stop := v.EntryPrice - v.Factor*std
		return price <= stop
	}
	// short
	stop := v.EntryPrice + v.Factor*std
	return price >= stop
}
