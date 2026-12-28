package strategy

// KRAClassicC073 implements a simple BTC market factor neutrality calculation.
// It is used for offline research and diagnostic purposes only.
// The algorithm computes basic descriptive statistics and the Pearson
// correlation between BTC and the given market factor series.
//
// All input data must be of the same length. The function returns a
// NeutralityResult containing means, standard deviations and the
// correlation coefficient. Errors are returned for invalid input.
//
// The implementation is deterministic, uses only the standard library, and
// has no side‑effects.

import (
	"errors"
	"math"
)

// NeutralityResult holds key statistical outputs for BTC vs. market factor.
type KRAC073NeutralityResult struct {
	BTCMean            float64
	MarketMean         float64
	BTCStdDev          float64
	MarketStdDev       float64
	PearsonCorrelation float64
}

// ComputeNeutrality calculates descriptive statistics and the Pearson
// correlation coefficient between two equally sized, aligned series. The
// series represent BTC returns and a market factor returns.
func KRAC073ComputeNeutrality(btc, market []float64) (KRAC073NeutralityResult, error) {
	if len(btc) == 0 || len(market) == 0 {
		return KRAC073NeutralityResult{}, errors.New("input slices must be non‑empty")
	}
	if len(btc) != len(market) {
		return KRAC073NeutralityResult{}, errors.New("input slices must have the same length")
	}

	btcMean := KRAC073mean(btc)
	marketMean := KRAC073mean(market)
	btcStd := KRAC073stddev(btc, btcMean)
	marketStd := KRAC073stddev(market, marketMean)
	cov := KRAC073covariance(btc, market, btcMean, marketMean)
	var corr float64
	if btcStd != 0 && marketStd != 0 {
		corr = cov / (btcStd * marketStd)
	}
	return KRAC073NeutralityResult{BTCMean: btcMean, MarketMean: marketMean, BTCStdDev: btcStd, MarketStdDev: marketStd, PearsonCorrelation: corr}, nil
}

// mean computes the arithmetic mean of the slice.
func KRAC073mean(xs []float64) float64 {
	sum := 0.0
	for _, v := range xs {
		sum += v
	}
	return sum / float64(len(xs))
}

// stddev returns the population standard deviation given the mean.
func KRAC073stddev(xs []float64, meanVal float64) float64 {
	if len(xs) <= 1 {
		return 0
	}
	var sumSq float64
	for _, v := range xs {
		sumSq += (v - meanVal) * (v - meanVal)
	}
	return math.Sqrt(sumSq / float64(len(xs)))
}

// covariance calculates the covariance between two equal‑length slices given their means.
func KRAC073covariance(x, y []float64, xMean, yMean float64) float64 {
	var sum float64
	for i, xv := range x {
		sy := y[i]
		sum += (xv - xMean) * (sy - yMean)
	}
	return sum / float64(len(x))
}
