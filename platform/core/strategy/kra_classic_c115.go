package strategy

import "fmt"

// KRAClassicC115 encapsulates logic for the C115 multi‑period strategy.
// It evaluates short-term (15m) price series against a 4‑hour window.
// In an offline diagnostic setting it simply looks at how the recent 4H
// average compares to the overall average.
// The logic is purposely simple to keep the test deterministic.

type KRAC115KRAClassicC115 struct{}

// Evaluate returns one of the actions "BUY", "SELL" or "HOLD" based on the
// comparison of the last 16 (4H) data points to the overall average.
// It requires at least 16 price points to run.
func (k *KRAC115KRAClassicC115) Evaluate(prices []float64) (string, error) {
	const window = 16 // 4H = 16 periods of 15min each
	if len(prices) < window {
		return "", fmt.Errorf("insufficient data: need at least %d points, got %d", window, len(prices))
	}

	var sumAll, sumWindow float64
	for _, p := range prices {
		sumAll += p
	}
	for i := len(prices) - window; i < len(prices); i++ {
		sumWindow += prices[i]
	}

	avgAll := sumAll / float64(len(prices))
	avgWin := sumWindow / float64(window)

	switch {
	case avgWin > avgAll*1.01:
		return "BUY", nil
	case avgWin < avgAll*0.99:
		return "SELL", nil
	default:
		return "HOLD", nil
	}
}
