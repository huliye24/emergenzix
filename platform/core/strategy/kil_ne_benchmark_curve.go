package strategy

import (
	"errors"
	"math"
)

// KILFE_NE12CumulativeExcess returns aligned cumulative excess returns and relative wealth ratio differences.
// It validates input length, non‑finite values, and that benchmark wealth stays positive.
// The function never mutates the provided slices.
func KILFE_NE12CumulativeExcess(comparable, benchmark []float64) (diffCumulative []float64, relative []float64, err error) {
	if len(comparable) == 0 || len(benchmark) == 0 {
		return nil, nil, errors.New("input slices must be non-empty")
	}
	if len(comparable) != len(benchmark) {
		return nil, nil, errors.New("input slices must be of equal length")
	}

	diffCumulative = make([]float64, len(comparable))
	relative = make([]float64, len(benchmark))

	cumReturnComp, cumReturnBench := 0.0, 0.0
	wealthComp, wealthBench := 1.0, 1.0

	for i := 0; i < len(comparable); i++ {
		comp := comparable[i]
		bench := benchmark[i]

		if math.IsInf(comp, 0) || math.IsNaN(comp) || math.IsInf(bench, 0) || math.IsNaN(bench) {
			return nil, nil, errors.New("non-finite return values are not allowed")
		}

		cumReturnComp += comp
		cumReturnBench += bench
		diffCumulative[i] = cumReturnComp - cumReturnBench

		wealthComp *= 1.0 + comp
		wealthBench *= 1.0 + bench
		if wealthBench <= 0 {
			return nil, nil, errors.New("benchmark cumulative wealth became non-positive")
		}
		relative[i] = wealthComp/wealthBench - 1.0
	}
	return diffCumulative, relative, nil
}
