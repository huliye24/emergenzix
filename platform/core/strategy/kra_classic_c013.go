package strategy

import (
	"fmt"
	"math"
)

// IchimokuResult holds the computed Ichimoku indicator lines.
// Each slice is aligned with the input time series index. Undefined
// values are represented by math.NaN().
//
// TenkanSen (Conversion line) uses 9‑period look‑back.
// KijunSen (Base line)   uses 26‑period look‑back.
// SenkouSpanA is the average of TenkanSen and KijunSen, projected
// 26 periods ahead.
// SenkouSpanB is the 52‑period look‑back high/low average, projected
// 26 periods ahead.
// ChikouSpan is the close price projected 26 periods back.
//
// The indicator follows the standard Ichimoku Kinko Hyo calculations.
// It operates purely on historical data; no future values are accessed.
//
// Data must be sorted chronologically, index 0 being the oldest bar.
// The slices are of equal length as the input.
//
// This implementation is deterministic and suitable for offline
// research and regression testing.

type T900x329IchimokuResult struct {
	Tenkan []float64
	Kijun  []float64
	SpanA  []float64
	SpanB  []float64
	Chikou []float64
}

// NewIchimoku computes the Ichimoku indicator from high, low and close series.
// It returns an IchimokuResult where undefined values are math.NaN() because
// the required look‑back window is not yet available.
func T900x329NewIchimoku(high, low, close []float64) (*T900x329IchimokuResult, error) {
	n := len(high)
	if len(low) != n || len(close) != n {
		return nil, fmt.Errorf("high, low, and close slices must be same length")
	}
	if n == 0 {
		return &T900x329IchimokuResult{
			Tenkan: make([]float64, 0),
			Kijun:  make([]float64, 0),
			SpanA:  make([]float64, 0),
			SpanB:  make([]float64, 0),
			Chikou: make([]float64, 0),
		}, nil
	}

	tenkan := make([]float64, n)
	kijun := make([]float64, n)
	spanA := make([]float64, n)
	spanB := make([]float64, n)
	chikou := make([]float64, n)

	// Initialize spans with NaN to avoid zero defaults.
	for i := 0; i < n; i++ {
		spanA[i] = math.NaN()
		spanB[i] = math.NaN()
	}

	for i := 0; i < n; i++ {
		// Tenkan‑Sen (9‑period)
		if i >= 8 {
			maxH := high[i]
			minL := low[i]
			for j := i - 8; j <= i; j++ {
				if high[j] > maxH {
					maxH = high[j]
				}
				if low[j] < minL {
					minL = low[j]
				}
			}
			tenkan[i] = (maxH + minL) / 2.0
		} else {
			tenkan[i] = math.NaN()
		}

		// Kijun‑Sen (26‑period)
		if i >= 25 {
			maxH := high[i]
			minL := low[i]
			for j := i - 25; j <= i; j++ {
				if high[j] > maxH {
					maxH = high[j]
				}
				if low[j] < minL {
					minL = low[j]
				}
			}
			kijun[i] = (maxH + minL) / 2.0
		} else {
			kijun[i] = math.NaN()
		}

		// Spans projected 26 periods ahead
		if i+26 < n {
			if !math.IsNaN(tenkan[i]) && !math.IsNaN(kijun[i]) {
				spanA[i+26] = (tenkan[i] + kijun[i]) / 2.0
			} else {
				spanA[i+26] = math.NaN()
			}
		}

		if i >= 51 && i+26 < n {
			maxH := high[i]
			minL := low[i]
			for j := i - 51; j <= i; j++ {
				if high[j] > maxH {
					maxH = high[j]
				}
				if low[j] < minL {
					minL = low[j]
				}
			}
			spanB[i+26] = (maxH + minL) / 2.0
		}

		// Chikou Span
		if i >= 26 {
			chikou[i] = close[i-26]
		} else {
			chikou[i] = math.NaN()
		}
	}

	return &T900x329IchimokuResult{Tenkan: tenkan, Kijun: kijun, SpanA: spanA, SpanB: spanB, Chikou: chikou}, nil
}

// CandlesInfo provides convenience for real data extraction from a series of candles.
// This type is not used directly but may serve as a model for unit tests.
type T900x329CandlesInfo struct {
	High  []float64
	Low   []float64
	Close []float64
}

// FromCandles constructs a new IchimokuResult from a slice of CandlesInfo.
func T900x329FromCandles(cxs []T900x329CandlesInfo) (*T900x329IchimokuResult, error) {
	if len(cxs) == 0 {
		return &T900x329IchimokuResult{Tenkan: []float64{}, Kijun: []float64{}, SpanA: []float64{}, SpanB: []float64{}, Chikou: []float64{}}, nil
	}
	n := len(cxs[0].High)
	high := make([]float64, n)
	low := make([]float64, n)
	close := make([]float64, n)
	for i := 0; i < n; i++ {
		high[i] = cxs[0].High[i]
		low[i] = cxs[0].Low[i]
		close[i] = cxs[0].Close[i]
	}
	return T900x329NewIchimoku(high, low, close)
}
