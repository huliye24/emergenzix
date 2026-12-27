package strategy

// Updated from #468: Added divergence logic and EMA/ MACD utilities.

import "github.com/huliye24/emergenzix/platform/core/domain"

// ComputeEMA returns the exponential moving average of the provided prices
// with the specified period. The result slice has the same length as
// prices. For the first element, the EMA is simply the first price.
func KRAC155ComputeEMA(prices []float64, period int) []float64 {
	if len(prices) == 0 {
		return []float64{}
	}
	k := 2.0 / float64(period+1)
	ema := make([]float64, len(prices))
	ema[0] = prices[0]
	for i := 1; i < len(prices); i++ {
		ema[i] = k*prices[i] + (1-k)*ema[i-1]
	}
	return ema
}

// ComputeMACD calculates the MACD line, signal line, and histogram for
// the provided price series. Default periods are 12 for the fast EMA, 26
// for the slow EMA and 9 for the signal EMA. The returned slices have the
// same length as the input prices.
func KRAC155ComputeMACD(prices []float64) (macd, signal, hist []float64) {
	fast := 12
	slow := 26
	signalPeriod := 9

	fastEMA := KRAC155ComputeEMA(prices, fast)
	slowEMA := KRAC155ComputeEMA(prices, slow)
	macd = make([]float64, len(prices))
	for i := range prices {
		macd[i] = fastEMA[i] - slowEMA[i]
	}

	signal = KRAC155ComputeEMA(macd, signalPeriod)
	hist = make([]float64, len(prices))
	for i := range prices {
		hist[i] = macd[i] - signal[i]
	}
	return
}

// localMinima returns the indices of local minima in vals. An element at i
// is considered a local minimum if vals[i] < vals[i-1] and vals[i] < vals[i+1].
func KRAC155localMinima(vals []float64) []int {
	indices := []int{}
	for i := 1; i+1 < len(vals); i++ {
		if vals[i] < vals[i-1] && vals[i] < vals[i+1] {
			indices = append(indices, i)
		}
	}
	return indices
}

// localMaxima returns the indices of local maxima in vals.
func KRAC155localMaxima(vals []float64) []int {
	indices := []int{}
	for i := 1; i+1 < len(vals); i++ {
		if vals[i] > vals[i-1] && vals[i] > vals[i+1] {
			indices = append(indices, i)
		}
	}
	return indices
}

// KraClassicC155 analyzes the provided bars for MACD divergence patterns.
// It returns booleans indicating whether double or triple bullish/divergence
// have been detected. Only the close prices of the bars are used for the
// MACD calculation, and the histogram is derived from the MACD line and its
// signal. The detection logic looks for consecutive local minima (bullish)
// or maxima (bearish) where the price moves in the opposite direction of the
// histogram value. Two consecutive bullish divergences set doubleBull to
// true; three consecutive set tripleBull. The bearish counterparts are
// handled analogously.
func KRAC155KraClassicC155(bars []domain.Bar) (doubleBull, tripleBull, doubleBear, tripleBear bool) {
	if len(bars) < 3 {
		return
	}

	closing := make([]float64, len(bars))
	for i, b := range bars {
		closing[i] = b.Close
	}

	_, _, hist := KRAC155ComputeMACD(closing)

	minIdx := KRAC155localMinima(closing)
	maxIdx := KRAC155localMaxima(closing)

	// Detect bullish divergences based on consecutive local minima.
	count := 0
	for i := 1; i < len(minIdx); i++ {
		idxPrev := minIdx[i-1]
		idxCurr := minIdx[i]
		if closing[idxCurr] >= closing[idxPrev] {
			continue
		}
		if hist[idxCurr] <= hist[idxPrev] {
			continue
		}
		count++
		if count >= 3 {
			tripleBull = true
			break
		} else if count >= 2 {
			doubleBull = true
		}
	}

	// Detect bearish divergences based on consecutive local maxima.
	count = 0
	for i := 1; i < len(maxIdx); i++ {
		idxPrev := maxIdx[i-1]
		idxCurr := maxIdx[i]
		if closing[idxCurr] <= closing[idxPrev] {
			continue
		}
		if hist[idxCurr] >= hist[idxPrev] {
			continue
		}
		count++
		if count >= 3 {
			tripleBear = true
			break
		} else if count >= 2 {
			doubleBear = true
		}
	}

	return
}
