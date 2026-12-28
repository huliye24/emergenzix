package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// KraClassicC185 implements a simple breakout‑and‑recovery diagnostic for offline data.
// It only inspects historical bars and reports whether a breakout and
// subsequent recovery were observed, as well as the net profit after
// accounting for a flat trade cost.
//
// The logic assumptions are:
//   • Breakout: the close of a bar exceeds the high of the previous bar.
//   • Recovery: any subsequent close falls below the low of the bar
//     immediately following the breakout.
//   • Net profit = exitPrice - entryPrice - 2*tradeCost.
//   • If the profit is negative the function still reports the recovery.
//
// The implementation is intentionally side‑effect free and works only
// with immutable input slices.
//
// No Live or Order logic is involved.

type KraClassicC185 struct{}

func (k *KraClassicC185) Detect(bars []domain.Bar, tradeCost float64) (breakout bool, recovery bool, netProfit float64) {
	// Guard against insufficient data – a breakout requires at least 2 bars
	// and a possible recovery requires a third.
	if len(bars) < 3 {
		return false, false, 0
	}

	var entryPrice float64

	// Scan for the breakout.
	for i := 1; i < len(bars); i++ {
		prev := bars[i-1]
		curr := bars[i]
		if curr.Close > prev.High {
			breakout = true
			entryPrice = curr.Close

			// Define the low of the bar immediately after the breakout.
			if i+1 >= len(bars) {
				// No following bar – cannot find recovery.
				break
			}
			recoveryLow := bars[i+1].Low

			// Search subsequent bars for a recovery.
			for j := i + 2; j < len(bars); j++ {
				c := bars[j]
				if c.Close < recoveryLow {
					recovery = true
					exitPrice := c.Close
					netProfit = exitPrice - entryPrice - 2*tradeCost
					break
				}
			}

			break
		}
	}

	return breakout, recovery, netProfit
}
