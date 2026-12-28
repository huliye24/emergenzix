package strategy

import (
	"errors"
	"math"
)

type KRAC060KRAClassicC060Result struct {
	FinalValue float64
	Turnover   float64
	Costs      float64
	Rebalances int
	Status     string
}

// KRAClassicC060Rebalance compares fixed-date and fixed-deviation rebalancing
// of a constant-proportion portfolio. Weights are long-only and sum to one.
func KRAC060KRAClassicC060Rebalance(target []float64, prices [][]float64, mode string, threshold, feeBps, initial float64) (KRAC060KRAClassicC060Result, error) {
	out := KRAC060KRAClassicC060Result{Status: "OK"}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	n := len(target)
	if n == 0 || n > 256 || len(prices) < 2 || initial <= 0 || feeBps < 0 || !finite(initial) || !finite(feeBps) ||
		(mode != "date" && mode != "deviation") || (mode == "deviation" && (threshold <= 0 || !finite(threshold))) {
		return out, errors.New("invalid portfolio inputs")
	}
	sum := 0.0
	for _, w := range target {
		if w < 0 || !finite(w) {
			return out, errors.New("invalid target weight")
		}
		sum += w
	}
	if math.Abs(sum-1) > 1e-9 {
		return out, errors.New("target weights must sum to one")
	}
	for _, row := range prices {
		if len(row) != n {
			return out, errors.New("price row length mismatch")
		}
		for _, p := range row {
			if p <= 0 || !finite(p) {
				return out, errors.New("invalid price")
			}
		}
	}
	shares := make([]float64, n)
	value := initial
	for i := 0; i < n; i++ {
		shares[i] = target[i] * initial / prices[0][i]
	}
	for step := 1; step < len(prices); step++ {
		current := make([]float64, n)
		value = 0
		for i := 0; i < n; i++ {
			current[i] = shares[i] * prices[step][i]
			value += current[i]
		}
		if value <= 0 || !finite(value) {
			return out, errors.New("portfolio value overflow")
		}
		drift := 0.0
		for i := 0; i < n; i++ {
			if d := math.Abs(current[i]/value - target[i]); d > drift {
				drift = d
			}
		}
		rebalance := mode == "date" || drift >= threshold
		if !rebalance {
			continue
		}
		deltaSum := 0.0
		for i := 0; i < n; i++ {
			deltaSum += math.Abs(target[i]*value - current[i])
		}
		turnover := deltaSum / (2 * value)
		cost := turnover * feeBps / 10000 * value
		if !finite(turnover) || !finite(cost) || cost > value {
			return out, errors.New("rebalance cost overflow")
		}
		value -= cost
		out.Turnover += turnover
		out.Costs += cost
		out.Rebalances++
		for i := 0; i < n; i++ {
			shares[i] = target[i] * value / prices[step][i]
		}
	}
	final := 0.0
	last := prices[len(prices)-1]
	for i := 0; i < n; i++ {
		final += shares[i] * last[i]
	}
	if !finite(final) {
		return out, errors.New("final value overflow")
	}
	out.FinalValue = final
	return out, nil
}
