package historical

import (
	"fmt"
	"math"
)

// OHLC represents a single trading bar.
// All fields must be positive finite values and satisfy L <= min(O,C) <= max(O,C) <= H.
// Invalid bars cause estimator functions to return an error.

type OHLC struct {
	O float64
	H float64
	L float64
	C float64
}

var ln2 = math.Log(2)

func isValidOHLC(b OHLC) bool {
	if math.IsNaN(b.O) || math.IsInf(b.O, 0) || math.IsNaN(b.H) || math.IsInf(b.H, 0) || math.IsNaN(b.L) || math.IsInf(b.L, 0) || math.IsNaN(b.C) || math.IsInf(b.C, 0) {
		return false
	}
	if b.L <= 0 || b.H <= 0 {
		return false
	}
	lower := math.Min(b.O, b.C)
	upper := math.Max(b.O, b.C)
	return b.L <= lower && upper <= b.H
}

// Parkinson estimates the Parkinson volatility contribution per bar.
func Parkinson(bars []OHLC) (mean float64, n int, perBar []float64, err error) {
	if len(bars) > 1000000 {
		return 0, 0, nil, fmt.Errorf("bar budget")
	}
	if len(bars) == 0 {
		return 0, 0, nil, nil
	}
	sum := 0.0
	per := make([]float64, 0, len(bars))
	for i, b := range bars {
		if !isValidOHLC(b) {
			return 0, 0, nil, fmt.Errorf("invalid bar at index %d: %+v", i, b)
		}
		rl := rangeLog(b.H, b.L)
		contrib := rl * rl / (4 * ln2)
		if contrib < 0 || math.IsNaN(contrib) || math.IsInf(contrib, 0) {
			return 0, 0, nil, fmt.Errorf("invalid variance")
		}
		per = append(per, contrib)
		sum += contrib
	}
	n = len(per)
	if n > 0 {
		mean = sum / float64(n)
	}
	return mean, n, per, nil
}

// GKSimplified estimates the simplified Garman-Klass contribution per bar.
func GKSimplified(bars []OHLC) (mean float64, n int, perBar []float64, err error) {
	if len(bars) > 1000000 {
		return 0, 0, nil, fmt.Errorf("bar budget")
	}
	if len(bars) == 0 {
		return 0, 0, nil, nil
	}
	sum := 0.0
	per := make([]float64, 0, len(bars))
	k := 2*ln2 - 1
	for i, b := range bars {
		if !isValidOHLC(b) {
			return 0, 0, nil, fmt.Errorf("invalid bar at index %d: %+v", i, b)
		}
		rl := rangeLog(b.H, b.L)
		ro := rangeLog(b.C, b.O)
		contrib := 0.5*rl*rl - k*ro*ro
		if contrib < 0 || math.IsNaN(contrib) || math.IsInf(contrib, 0) {
			return 0, 0, nil, fmt.Errorf("invalid variance")
		}
		per = append(per, contrib)
		sum += contrib
	}
	n = len(per)
	if n > 0 {
		mean = sum / float64(n)
	}
	return mean, n, per, nil
}

func rangeLog(x, y float64) float64 {
	if math.Abs(x-y) < y/2 {
		return math.Log1p((x - y) / y)
	}
	return math.Log(x) - math.Log(y)
}

// OrderedRangeVariance assumes continuous trading within bars. No overnight correction.
func OrderedRangeVariance(times []int64, bars []OHLC) (parkinson, gk float64, n int, err error) {
	if len(times) != len(bars) || len(times) == 0 || len(times) > 1000000 {
		return 0, 0, 0, fmt.Errorf("shape")
	}
	for i := 1; i < len(times); i++ {
		if times[i] <= times[i-1] {
			return 0, 0, 0, fmt.Errorf("chronology")
		}
	}
	parkinson, n, _, err = Parkinson(bars)
	if err != nil {
		return
	}
	gk, _, _, err = GKSimplified(bars)
	return
}
