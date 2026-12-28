package strategy

const lossThresholdFactor = 0.2

// SimulatePosition runs an offline risk simulation for a position at a given
// entry price and quantity. It iterates over the provided price series,
// updates cumulative PnL at each step, and forces a liquidation when the
// loss exceeds lossThresholdFactor of the initial position value.
// It returns the cumulative PnL up to the point of liquidation, a flag
// indicating whether liquidation occurred, and the number of price steps
// examined.
func SimulatePosition(entryPrice, qty float64, priceSeries []float64) (float64, bool, int) {
    if qty == 0 || entryPrice == 0 {
        return 0, false, 0
    }
    notional := entryPrice * qty
    threshold := lossThresholdFactor * notional
    var pnl float64
    for i, p := range priceSeries {
        pnl += (p - entryPrice) * qty
        if abs(pnl) >= threshold {
            // force liquidation at this step
            return pnl, true, i + 1
        }
    }
    return pnl, false, len(priceSeries)
}

func abs(x float64) float64 {
    if x < 0 {
        return -x
    }
    return x
}
