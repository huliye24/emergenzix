package strategy

import "fmt"

// Candlestick represents a market bar with OHLC and Volume data.
// The fields are in ascending order of importance for readability.
// All values are expected to be real numbers.
//
// This type is kept minimal and deliberately exported so that external
// packages (e.g., tests) can construct their own input slices.
//
// Note: Volume must be non‑negative. If zero volume is provided, the
// indicator will treat it as neutral for that period.
//
// Example usage:
//  candles := []Candlestick{{High:10, Low:5, Close:8, Volume:100}, ...}
//  cmf := ChaikinMoneyFlow(candles, 3)
//
// End.
//
// Author: Codex.

type T900x340Candlestick struct {
	High   float64
	Low    float64
	Close  float64
	Volume float64
}

// ChaikinMoneyFlow calculates the Chaikin Money Flow (CMF) indicator for a
// slice of candlesticks over the specified period. The function returns a
// slice of CMF values aligned with the ending bar of each window. For a
// window of period N, the CMF is:
//
//	Σ((2*Close - High - Low) * Volume) / Σ(Volume)
//
// Parameters:
//
//	candles: slice of Candlestick data in chronological order.
//	period: number of consecutive bars to base the calculation on.
//
// The function enforces the following semantics:
//   - period must be > 0; otherwise an error is returned.
//   - If the input slice has fewer than period bars, an empty slice and nil
//     error are returned.
//   - When volume sum for a window is zero, the CMF for that window is
//     set to 0.0 to avoid division by zero.
//   - The returned slice length is len(candles)-period+1.
//
// The implementation is purely functional, has no external dependencies
// and compiles with Go 1.22.
func T900x340ChaikinMoneyFlow(candles []T900x340Candlestick, period int) ([]float64, error) {
	if period <= 0 {
		return nil, fmt.Errorf("period must be positive, got %d", period)
	}
	n := len(candles)
	if n < period {
		return []float64{}, nil
	}
	result := make([]float64, 0, n-period+1)
	for i := period - 1; i < n; i++ {
		var sumNumer float64
		var sumVol float64
		for j := i - period + 1; j <= i; j++ {
			c := candles[j]
			mfm := (2*c.Close - c.High - c.Low)
			sumNumer += mfm * c.Volume
			sumVol += c.Volume
		}
		if sumVol == 0 {
			result = append(result, 0)
		} else {
			result = append(result, sumNumer/sumVol)
		}
	}
	return result, nil
}
