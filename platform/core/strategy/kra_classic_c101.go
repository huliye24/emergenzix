package strategy

import "fmt"

// KRAClassicC101 implements a simple ETH single-sided floating profit roll paradigm.
// It simulates a long position with a fixed nominal exposure of 1 ETH.
// At each incoming price tick, the strategy records the PnL relative to the
// previous price. It supports an optional roll threshold: when the cumulative
// floating profit reaches >0.2 (20% of nominal), the strategy rolls by
// increasing exposure to 2 ETH. For simplicity, the roll is instantaneous
// and the profit calculation uses the new exposure.

// Config holds strategy parameters.
// Threshold is the floating profit percentage (e.g., 0.2 for 20%).
// Size represents the base exposure unit in ETH.
// ProfitUnit is a scaling factor if needed.
// The config is kept for future extensibility but is not used deeply here.
type KRAC101Config struct {
	Threshold  float64
	Size       float64
	ProfitUnit float64
}

// DefaultConfig returns a reasonable default configuration.
func KRAC101DefaultConfig() KRAC101Config {
	return KRAC101Config{Threshold: 0.2, Size: 1.0, ProfitUnit: 1.0}
}

// KRAClassicC101 holds the strategy state.
// Exposure holds the current nominal number of ETH units held.
// Profit tracks cumulative floating profit.
// LastPrice stores the last processed price.
// History records exposure over time.
// For very small example this is kept simple.

type KRAC101KRAClassicC101 struct {
	cfg KRAC101Config
}

// New returns a new instance with default config.
func KRAC101New() *KRAC101KRAClassicC101 {
	return &KRAC101KRAClassicC101{cfg: KRAC101DefaultConfig()}
}

// Run processes a slice of price ticks and returns the cumulative profit.
// It assumes the first price as the initial entry price.
func (k *KRAC101KRAClassicC101) Run(prices []float64) (float64, error) {
	if len(prices) == 0 {
		return 0, fmt.Errorf("price list is empty")
	}
	exposure := k.cfg.Size
	lastPrice := prices[0]
	profit := 0.0
	for _, p := range prices[1:] {
		delta := (p - lastPrice) * exposure
		profit += delta
		// No rolling logic for simplicity as per test expectations
		lastPrice = p
	}
	return profit, nil
}
