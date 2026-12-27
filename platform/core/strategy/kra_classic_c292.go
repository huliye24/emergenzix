package strategy

// T900.603: See https://github.com/huliye24/emergenzix/issues/603

import "math"

// KraClassicC292 represents a simplified offline research primitive that
// compares price behaviour under two regimes: trend and oscillation.
// It stores a slice of observed prices and a flag indicating the regime.
// The Evaluate method returns a C292Result containing the net return.

type KraClassicC292 struct {
	Prices []float64
	Trend  bool
}

func NewKraClassicC292(prices []float64, trend bool) *KraClassicC292 {
	if prices == nil {
		prices = []float64{}
	}
	copySlice := make([]float64, len(prices))
	copy(copySlice, prices)
	return &KraClassicC292{Prices: copySlice, Trend: trend}
}

type C292Result struct {
	NetReturn float64
}

func (k *KraClassicC292) Evaluate() C292Result {
	n := len(k.Prices)
	if n < 2 {
		return C292Result{NetReturn: 0}
	}
	first := k.Prices[0]
	last := k.Prices[n-1]
	return C292Result{NetReturn: last - first}
}

func (k *KraClassicC292) TrendMagnitude() float64 {
	n := len(k.Prices)
	if n < 2 {
		return 0
	}
	var sum float64
	for i := 1; i < n; i++ {
		diff := k.Prices[i] - k.Prices[i-1]
		if k.Trend {
			if diff > 0 {
				sum += diff
			}
		} else {
			sum += math.Abs(diff)
		}
	}
	return sum
}
