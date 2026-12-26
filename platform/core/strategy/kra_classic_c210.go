package strategy

// K210 represents a simple bidirectional volatility strategy.
// It takes a long position on a bullish price and a short position
// on a bearish price. Fees are applied proportionally to each leg.
// The strategy returns the total fee cost and the net profit of the
// trade assuming the price moves to the opposite side.

type K210 struct{}

// NewK210 creates a new K210 strategy instance.
func NewK210() *K210 { return &K210{} }

// Trade calculates the cost and net profit for a single trade.
// Parameters:
//   bullPrice - price at which a long leg is entered.
//   bearPrice - price at which a short leg is entered.
// It returns the total fee cost and the net profit assuming the long leg
// gains and the short leg loses exactly the difference between the two
// prices. The fee is 0.1% of each leg.
func (k *K210) Trade(bullPrice, bearPrice float64) (cost, profit float64) {
	cost = 0.001 * (bullPrice + bearPrice)
	profit = bullPrice - bearPrice - cost
	return
}
