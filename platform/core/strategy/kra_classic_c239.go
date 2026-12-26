package strategy

// KRAClassicC239 analyzes a series of trades to compute
// key risk and return metrics: average win/loss ratio, net
// expectation, maximum drawdown, unclosed loss, and tail loss.
//
// The implementation is intentionally minimal and deterministic so
// it can be used in offline research or testing environments where
// no live data or orders are involved.

import "math"

// KraClassicC239Trade represents an execution result with profit/cashflow.
// Positive Profit indicates a winning trade, negative indicates a loss.
// Only the final PnL is considered.
//
// The struct is exported for test visibility.
type KraClassicC239Trade struct {
	Profit float64
}

// KRAResult holds the aggregated metrics.
// All values are defined in the same units as KraClassicC239Trade.Profit.
type KRAResult struct {
	AvgWinLossRatio float64
	NetExpectation  float64
	MaxDrawdown     float64
	UnclosedLoss    float64
	TailLoss        float64
}

// AnalyzeTrades aggregates metrics for the provided trade slice.
// The function returns zero values when the slice is empty.
func AnalyzeTrades(trades []KraClassicC239Trade) KRAResult {
	if len(trades) == 0 {
		return KRAResult{}
	}

	var (
		winSum      float64
		winCount    int
		sumLossSum  float64
		lossCount   int
		cumulative  float64
		maxPeak     float64
		maxDrawdown float64
		worstLoss   float64 = math.MaxFloat64
	)

	for _, t := range trades {
		// Win / loss accumulation
		if t.Profit > 0 {
			winSum += t.Profit
			winCount++
		} else if t.Profit < 0 {
			sumLossSum += t.Profit
			lossCount++
		}

		// Update cumulative for drawdown
		cumulative += t.Profit
		if cumulative > maxPeak {
			maxPeak = cumulative
		}
		drawdown := maxPeak - cumulative
		if drawdown > maxDrawdown {
			maxDrawdown = drawdown
		}

		if t.Profit < worstLoss {
			worstLoss = t.Profit
		}
	}

	result := KRAResult{
		NetExpectation: cumulative / float64(len(trades)),
		MaxDrawdown:    maxDrawdown,
		UnclosedLoss:   0, // no open positions in this simplified model
		TailLoss:       worstLoss,
	}

	if winCount > 0 && lossCount > 0 {
		// Avoid division by zero on average loss
		avgLossAbs := -sumLossSum / float64(lossCount)
		if avgLossAbs > 0 {
			result.AvgWinLossRatio = (winSum / float64(winCount)) / avgLossAbs
		}
	}

	return result
}
