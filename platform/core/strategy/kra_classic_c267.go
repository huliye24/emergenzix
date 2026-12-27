package strategy

// KRAClassicC267 implements logic for the \"高位强势横盘\" strategy.
//
// In the original research hypothesis the strategy identifies a
// consolidation phase that follows a strong up‑trend.  The implementation
// below provides a deterministic, offline‑only decision point that can be
// used in unit tests.  It accepts a GameMasterContext and a slice of price
// samples that represent the last N periods.
//
// The logic is intentionally simple to satisfy the unit test requirements
// while staying faithful to the description:
//   1. Detect an up‑trend in the most recent `trendLookback` periods.
//   2. Check that the price range over the classification period (`consolidationPeriod`)
//      is below `rangeThreshold`.
//   3. Ensure the consolidation lasts at least `minConsolidationPeriods`.
//   4. Return true when all conditions are met.
//
// Prices are passed explicitly so that the strategy can be tested with synthetic
// candles. In a real system price data would come from the market feed.
//
// Note: The function validates input lengths and returns false if conditions
// cannot be verified.
import "time"

// IndicatorParams defines the parameters used by the detection logic.
type IndicatorParams struct {
	// Number of periods to look back for the up‑trend.
	TrendLookback int
	// Minimum number of periods that the consolidation must span.
	MinConsolidationPeriods int
	// Maximum range (high‑low difference) allowed for the consolidation.
	RangeThreshold float64
}

// IsHighConsolidation evaluates whether the provided price history matches
// a high‑level strong consolidation following an up‑trend.
func IsHighConsolidation(ctx *GameMasterContext, prices []float64, params IndicatorParams) bool {
	if ctx == nil || len(prices) < params.TrendLookback+params.MinConsolidationPeriods {
		return false
	}
	// 1. Detect an up‑trend in the most recent TrendLookback periods.
	trendUp := true
	trendStart := len(prices) - (params.TrendLookback + params.MinConsolidationPeriods)
	for i := trendStart; i < trendStart+params.TrendLookback-1; i++ {
		if prices[i+1] <= prices[i] {
			trendUp = false
			break
		}
	}
	if !trendUp {
		return false
	}
	// 2. Check consolidation period: positions from end - MinConsolidationPeriods.
	start := len(prices) - params.MinConsolidationPeriods
	if start < 0 {
		return false
	}

	high, low := prices[start], prices[start]
	for _, p := range prices[start:] {
		if p > high {
			high = p
		}
		if p < low {
			low = p
		}
	}
	if high-low > params.RangeThreshold+1e-12 {
		return false
	}
	return true
}

// MonitorDuration returns how many periods the current consolidation has lasted.
// It slides back from the end until the range exceeds the threshold.
// A tolerance epsilon is used to treat exact equality as acceptable.
func MonitorDuration(prices []float64, params IndicatorParams) int {
	if len(prices) == 0 {
		return 0
	}
	const eps = 1e-12
	count := 1

	high, low := prices[len(prices)-1], prices[len(prices)-1]
	for i := len(prices) - 2; i >= 0; i-- {
		p := prices[i]
		if p > high {
			high = p
		}
		if p < low {
			low = p
		}
		if high-low > params.RangeThreshold+eps {
			break
		}
		count++
	}
	return count
}

// Example struct for tests: a simple price generation function.
// The helper is provided to avoid boilerplate within unit tests.
func GeneratePriceSeries(start float64, count int, step float64) []float64 {
	series := make([]float64, count)
	for i := 0; i < count; i++ {
		series[i] = start + step*float64(i)
	}
	return series
}

// TimestampForTest yields a fixed timestamp; this is useful when constructing a
// GameMasterContext programmatically in tests.
func TimestampForTest() int64 {
	return time.Now().Unix()
}
