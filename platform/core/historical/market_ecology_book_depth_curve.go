package historical

import (
	"errors"
	"sort"
)

// R275DepthLevel represents a single book level.
// Price must be positive. Qty must be positive.
// Example: R275DepthLevel{Price: 101.5, Qty: 20}
//go:generate -n

type R275DepthLevel struct {
	Price float64
	Qty   int
}

// DepthBucket aggregates depth for a specific price band.
// It holds the cumulative quantity and notional amount for that bucket.
// The bucket index is relative to the mid price.
//go:generate -n

type DepthBucket struct {
	Index    int
	Qty      int
	Notional float64
}

// ComputeDepthCurve calculates bid and ask depth curves for a given order book snapshot.
// bids and asks may be unsorted; the function validates, aggregates duplicate prices, and sorts them.
// intervalBP specifies the basis‑point width of each bucket and must be > 0.
// It returns the mid price, a slice of bid buckets, a slice of ask buckets, and an error.
func ComputeDepthCurve(bids, asks []R275DepthLevel, intervalBP int) (mid float64, bidBuckets, askBuckets []DepthBucket, err error) {
	if intervalBP <= 0 {
		return 0, nil, nil, errors.New("intervalBP must be > 0")
	}

	// Validate and aggregate bids
	if len(bids) > 0 {
		aggBid := make(map[float64]int)
		for _, lvl := range bids {
			if lvl.Price <= 0 {
				return 0, nil, nil, errors.New("bid price must be positive")
			}
			if lvl.Qty <= 0 {
				return 0, nil, nil, errors.New("bid qty must be positive")
			}
			aggBid[lvl.Price] += lvl.Qty
		}
		bids = make([]R275DepthLevel, 0, len(aggBid))
		for p, q := range aggBid {
			bids = append(bids, R275DepthLevel{Price: p, Qty: q})
		}
		sort.Slice(bids, func(i, j int) bool { return bids[i].Price > bids[j].Price })
	}

	// Validate and aggregate asks
	if len(asks) > 0 {
		aggAsk := make(map[float64]int)
		for _, lvl := range asks {
			if lvl.Price <= 0 {
				return 0, nil, nil, errors.New("ask price must be positive")
			}
			if lvl.Qty <= 0 {
				return 0, nil, nil, errors.New("ask qty must be positive")
			}
			aggAsk[lvl.Price] += lvl.Qty
		}
		asks = make([]R275DepthLevel, 0, len(aggAsk))
		for p, q := range aggAsk {
			asks = append(asks, R275DepthLevel{Price: p, Qty: q})
		}
		sort.Slice(asks, func(i, j int) bool { return asks[i].Price < asks[j].Price })
	}

	// Crossing check
	if len(bids) > 0 && len(asks) > 0 {
		if bids[0].Price >= asks[0].Price {
			return 0, nil, nil, errors.New("bid price crosses ask price")
		}
	}

	// Mid price
	if len(bids) > 0 && len(asks) > 0 {
		mid = (bids[0].Price + asks[0].Price) / 2
	} else if len(bids) > 0 {
		mid = bids[0].Price
	} else if len(asks) > 0 {
		mid = asks[0].Price
	} else {
		return 0, nil, nil, errors.New("both sides empty")
	}

	makeBuckets := func(levels []R275DepthLevel, isBid bool) []DepthBucket {
		var buckets []DepthBucket
		if len(levels) == 0 {
			return buckets
		}
		for _, lvl := range levels {
			var deltaBP float64
			if isBid {
				deltaBP = ((mid - lvl.Price) / mid) * 10000
			} else {
				deltaBP = ((lvl.Price - mid) / mid) * 10000
			}
			idx := int(deltaBP) / intervalBP
			if len(buckets) > 0 && buckets[len(buckets)-1].Index == idx {
				buckets[len(buckets)-1].Qty += lvl.Qty
				buckets[len(buckets)-1].Notional += lvl.Price * float64(lvl.Qty)
			} else {
				buckets = append(buckets, DepthBucket{Index: idx, Qty: lvl.Qty, Notional: lvl.Price * float64(lvl.Qty)})
			}
		}
		return buckets
	}

	bidBuckets = makeBuckets(bids, true)
	askBuckets = makeBuckets(asks, false)

	return mid, bidBuckets, askBuckets, nil
}
