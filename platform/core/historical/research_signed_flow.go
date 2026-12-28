package historical

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// TradeObservation represents a single trade observation within a bounded time window.
// The observation is assigned to a single bucket based on its Timestamp.
// Quantity must be strictly positive.
// Side must be "buy", "sell", or "unknown".
// ID must be unique across a batch.
// Timestamp must be >= rangeStart and < rangeEnd.
// The function does not modify the input slice.
// For bucket calculation, the bucket index is: floor((Timestamp-rangeStart)/bucketWidth).
// The number of buckets is ceil((rangeEnd-rangeStart)/bucketWidth).
// Empty buckets are those with no observations mapped to them.
// This function returns a Summary and a possible error.
func T900x186ComputeSignedFlow(obs []T900x186TradeObservation, bucketWidth time.Duration, rangeStart, rangeEnd time.Time) (T900x186Summary, error) {
	// Validate range.
	if !rangeStart.Before(rangeEnd) {
		return T900x186Summary{}, errors.New("invalid range: start must be before end")
	}
	if bucketWidth <= 0 {
		return T900x186Summary{}, errors.New("bucket width must be positive")
	}
	// Validate observations.
	seenIDs := make(map[string]struct{}, len(obs))
	for _, o := range obs {
		if o.ID == "" {
			return T900x186Summary{}, errors.New("observation id empty")
		}
		if _, ok := seenIDs[o.ID]; ok {
			return T900x186Summary{}, errors.New("duplicate id: " + o.ID)
		}
		seenIDs[o.ID] = struct{}{}
		if o.Qty <= 0 {
			return T900x186Summary{}, errors.New("quantity must be positive, got: " + T900x186formatQty(o.Qty))
		}
		switch o.Side {
		case "buy", "sell", "unknown":
		default:
			return T900x186Summary{}, errors.New("invalid side: " + o.Side)
		}
		if o.Timestamp.Before(rangeStart) || !o.Timestamp.Before(rangeEnd) {
			return T900x186Summary{}, errors.New("timestamp out of range for id: " + o.ID)
		}
	}

	// Compute positions.
	totalBuckets := int(math.Ceil(float64(rangeEnd.Sub(rangeStart)) / float64(bucketWidth)))
	bucketVolumes := make(map[int]float64, len(obs))
	summary := T900x186Summary{}

	for _, o := range obs {
		idx := int(o.Timestamp.Sub(rangeStart) / bucketWidth)
		bucketVolumes[idx] += o.Qty
		switch o.Side {
		case "buy":
			summary.BuyVolume += o.Qty
			summary.BuyCount++
		case "sell":
			summary.SellVolume += o.Qty
			summary.SellCount++
		case "unknown":
			summary.UnknownVolume += o.Qty
			summary.UnknownCount++
		}
	}

	// Empty buckets.
	summary.EmptyBuckets = totalBuckets - len(bucketVolumes)

	totalKnown := summary.BuyVolume + summary.SellVolume
	if totalKnown > 0 {
		summary.Imbalance = (summary.BuyVolume - summary.SellVolume) / totalKnown
	} else {
		summary.Imbalance = math.NaN()
	}
	totalAll := totalKnown + summary.UnknownVolume
	if totalAll > 0 {
		summary.UnknownFraction = summary.UnknownVolume / totalAll
	} else {
		summary.UnknownFraction = math.NaN()
	}

	return summary, nil
}

// formatQty formats a float for error message.
func T900x186formatQty(q float64) string { return fmt.Sprintf("%g", q) }

// Summary is the aggregated result of a flow analysis.
type T900x186Summary struct {
	BuyVolume       float64
	SellVolume      float64
	UnknownVolume   float64
	BuyCount        int
	SellCount       int
	UnknownCount    int
	Imbalance       float64
	UnknownFraction float64
	EmptyBuckets    int
}

// TradeObservation is the input record for ComputeSignedFlow.
type T900x186TradeObservation struct {
	ID        string
	Timestamp time.Time
	Qty       float64
	Side      string
}
