package strategy

import (
	"fmt"
	"math"
)

// RelativeTrend compares the recent trend of two price series over a given
// period, returning an integer that indicates whether the first series
// (btc) is trending higher, lower, or equal to the second series (eth).
//
// The function expects non‑empty, equally‑sized slices of price data, with
// indices ordered chronologically from oldest to newest. The period must be
// larger than zero and less than the number of data points.
//
// The trend of a series is defined as the percentage change between its
// last price and the price period steps ago. A positive change indicates an
// upward trend, a negative change a downward trend.
//
// The return values are:
//
//	 1  if BTC trend is greater than ETH trend
//	-1  if BTC trend is less than ETH trend
//	 0  if both trends are equal (within a tiny epsilon)
//
// Errors are returned for invalid input such as mismatched slice lengths
// or an impossible period.
func KRAC072RelativeTrend(btc, eth []float64, period int) (int, error) {
	if len(btc) == 0 || len(eth) == 0 {
		return 0, fmt.Errorf("price series cannot be empty")
	}
	if len(btc) != len(eth) {
		return 0, fmt.Errorf("price series lengths differ")
	}
	if period <= 0 {
		return 0, fmt.Errorf("period must be > 0")
	}
	if period >= len(btc) {
		return 0, fmt.Errorf("period too large for series length %d", len(btc))
	}

	btcReturn := (btc[len(btc)-1] / btc[len(btc)-period-1]) - 1
	ethReturn := (eth[len(eth)-1] / eth[len(eth)-period-1]) - 1

	const eps = 1e-9
	if math.Abs(btcReturn-ethReturn) < eps {
		return 0, nil
	}
	if btcReturn > ethReturn {
		return 1, nil
	}
	return -1, nil
}
