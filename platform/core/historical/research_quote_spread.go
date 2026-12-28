package historical

import (
	"errors"
	"math"
	"time"
)

// Quote represents a single snapshot of bid/ask market data.
// All prices and sizes must be finite.  Sizes may be zero on one side
// but the combined size must be positive.
// Timestamp must be in the past.
//
// The function ComputeMetrics validates the Quote and returns key
// snapshot statistics used in research.
type T900x184Quote struct {
	BidPrice, AskPrice float64
	BidSize, AskSize   float64
	Timestamp          time.Time
}

// Metrics holds the descriptive snapshot statistics produced by ComputeMetrics.
// Fields are expressed in the units indicated by their names.
//
// Midpoint – arithmetic average of BidPrice and AskPrice.
// SpreadAbsBP – absolute spread expressed as basis points relative to Midpoint.
// SpreadRelBP – relative spread expressed as basis points relative to Midpoint.
// Imbalance – (BidSize-AskSize)/(BidSize+AskSize).
// WeightedMidpoint – Stoikov micro‑price: (AskPrice*BidSize+BidPrice*AskSize)/(BidSize+AskSize).
// Each field is a finite number when ComputeMetrics returns nil error.
//
// If ComputeMetrics returns an error, the Metrics values are undefined.
//
// All arithmetic uses float64; if an overflow or NaN occurs we treat it as an error.
// The tests exercise finite values, crossings, zero sizes, empty metadata, and overflows.
type T900x184Metrics struct {
	Midpoint, SpreadAbsBP, SpreadRelBP, Imbalance, WeightedMidpoint float64
}

// ComputeMetrics validates a Quote and calculates derived snapshot metrics.
func T900x184ComputeMetrics(q T900x184Quote) (T900x184Metrics, error) {
	if q.Timestamp.IsZero() {
		return T900x184Metrics{}, errors.New("missing timestamp")
	}
	if q.Timestamp.After(time.Now()) {
		return T900x184Metrics{}, errors.New("timestamp in future")
	}
	if math.IsNaN(q.BidPrice) || math.IsInf(q.BidPrice, 0) ||
		math.IsNaN(q.AskPrice) || math.IsInf(q.AskPrice, 0) ||
		math.IsNaN(q.BidSize) || math.IsInf(q.BidSize, 0) ||
		math.IsNaN(q.AskSize) || math.IsInf(q.AskSize, 0) {
		return T900x184Metrics{}, errors.New("nonfinite price or size")
	}
	if q.BidSize < 0 || q.AskSize < 0 {
		return T900x184Metrics{}, errors.New("negative size")
	}
	totalSize := q.BidSize + q.AskSize
	if totalSize <= 0 {
		return T900x184Metrics{}, errors.New("zero or negative total size")
	}
	if q.BidPrice > q.AskPrice {
		return T900x184Metrics{}, errors.New("crossed bid>ask")
	}

	mid := (q.BidPrice + q.AskPrice) / 2
	if math.IsInf(mid, 0) || math.IsNaN(mid) {
		return T900x184Metrics{}, errors.New("midpoint overflow or NaN")
	}
	m := T900x184Metrics{Midpoint: mid}
	spread := q.AskPrice - q.BidPrice
	if mid != 0 {
		m.SpreadAbsBP = 100 * spread / mid
		m.SpreadRelBP = 100 * spread / mid
	}
	m.Imbalance = (q.BidSize - q.AskSize) / totalSize

	weighted := (q.AskPrice*q.BidSize + q.BidPrice*q.AskSize) / totalSize
	if math.IsInf(weighted, 0) || math.IsNaN(weighted) {
		return T900x184Metrics{}, errors.New("weighted midpoint overflow or NaN")
	}
	m.WeightedMidpoint = weighted
	return m, nil
}
