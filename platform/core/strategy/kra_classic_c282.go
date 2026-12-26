package strategy

// TrendMetrics holds performance measurements for a trading strategy.
// Return is the net cumulative return, Drawdown is the maximum adverse excursion
// expressed as a positive percentage, and Funding represents the total funding
// fee paid. Smaller Drawdown and Funding are better.
type TrendMetrics struct {
	Return   float64
	Drawdown float64
	Funding  float64
}

// KraClassicC282 determines whether the multi‑band trend hold provides
// better risk‑adjusted outcome than a single‑band exit strategy. It returns
// true when the multi‑band strategy outperforms on both return and drawdown
// while not incurring higher funding costs.
func KraClassicC282(single, multi TrendMetrics) bool {
	// Require higher return and tighter drawdown; funding must be no worse.
	if multi.Return > single.Return && multi.Drawdown < single.Drawdown && multi.Funding <= single.Funding {
		return true
	}
	return false
}
