package strategy

import (
	"errors"
)

// KRAClassicC192 represents the Classic C192 strategy.
// It provides a simplistic scoring mechanism based on the mean
// of two price series.
// The type is intentionally minimal for offline research.

type KRAClassicC192 struct{}

// Score calculates the difference between the mean of the BTC series and
// the mean of the ETH series. A non‑nil error is returned if either slice
// is empty.
func (k *KRAClassicC192) Score(btc, eth []float64) (float64, error) {
	if len(btc) == 0 {
		return 0, errors.New("btc slice is empty")
	}
	if len(eth) == 0 {
		return 0, errors.New("eth slice is empty")
	}
	btcMean, _ := ComputeMean(btc)
	ethMean, _ := ComputeMean(eth)
	return btcMean - ethMean, nil
}

// ComputeMean returns the arithmetic mean of a slice of float64 values.
// Returns an error if the slice is empty.
func ComputeMean(data []float64) (float64, error) {
	if len(data) == 0 {
		return 0, errors.New("empty slice")
	}
	var sum float64
	for _, v := range data {
		sum += v
	}
	return sum / float64(len(data)), nil
}
