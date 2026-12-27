package strategy

// PricePoint represents a simple price time point.
// For offline diagnostics, only the price value matters.
type KRAC120PricePoint struct {
	Price float64
}

// AnalysisResult holds diagnostic metrics for a strategy.
type KRAC120AnalysisResult struct {
	Breakout   bool
	Exhaustion bool
	// Costs is a placeholder for fee calculation.
	Costs float64
}

// ClassicC120 implements a deterministic offline diagnostic.
// It compares BTC, ETH perpetual histories and a synthetic path
// and marks breakout or exhaustion when synthetic extremes exceed
// the corresponding BTC/ETH extremes.
// This simplistic logic mimics the intent behind the complex
// PbD full path counter‑attack verification.

type KRAC120ClassicC120 struct{}

// Analyze performs the comparison.
// btc, eth, synthetic are slices of PricePoint representing
// historical price series. The function is deterministic and
// purely local; it does not touch external services.
func (c *KRAC120ClassicC120) Analyze(btc, eth, synthetic []KRAC120PricePoint) KRAC120AnalysisResult {
	// Handle nil or empty slices gracefully.
	minMax := func(s []KRAC120PricePoint) (min, max float64) {
		if len(s) == 0 {
			return 0, 0
		}
		min, max = s[0].Price, s[0].Price
		for _, p := range s[1:] {
			if p.Price < min {
				min = p.Price
			}
			if p.Price > max {
				max = p.Price
			}
		}
		return
	}

	btcMin, btcMax := minMax(btc)
	ethMin, ethMax := minMax(eth)
	synMin, synMax := minMax(synthetic)

	res := KRAC120AnalysisResult{}
	// Breakout: synthetic max surpasses either BTC or ETH max.
	if synMax > btcMax || synMax > ethMax {
		res.Breakout = true
	}
	// Exhaustion: synthetic min dips below both BTC and ETH min.
	if synMin < btcMin && synMin < ethMin {
		res.Exhaustion = true
	}
	// Costs placeholder: sum of absolute differences between synthetic and BTC extremes.
	res.Costs = (btcMax - btcMin) + (ethMax - ethMin)
	return res
}
