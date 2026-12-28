package strategy

import "fmt"

// Trade represents a market trade with a price and a traded volume.
// It is a simple, immutable value type used by VWAP calculations.
//
// Price should be expressed in the quote asset's unit. Volume should be in
// the base asset.

type T900x331Trade struct {
	Price  float64
	Volume float64
}

// ComputeVWAP calculates the weighted average price (VWAP) for executing a
// target volume using the provided slice of trades in chronological order.
// It emulates how a broker might fill an order by consuming the available
// depth of the order book or historical trades.
//
// The function consumes trades sequentially until the targetVolume is
// satisfied or there are no more trades.  If the target volume exceeds
// the sum of all trade volumes, the VWAP is computed over the entire
// provided trade set.
//
// Return values:
//
//	vwap  – the price indicator for the executed portion.
//	err   – nil if the calculation succeeded, or an error if the input is
//	        invalid (e.g. negative targetVolume).
//
// The algorithm is deterministic and relies only on standard library
// functions, guaranteeing reproducible results for the same inputs.
func T900x331ComputeVWAP(trades []T900x331Trade, targetVolume float64) (float64, error) {
	if targetVolume < 0 {
		return 0, fmt.Errorf("negative target volume %v", targetVolume)
	}
	if len(trades) == 0 {
		return 0, nil
	}

	var usedVolume float64
	var weightedSum float64

	for _, tr := range trades {
		if usedVolume >= targetVolume {
			break
		}
		remaining := targetVolume - usedVolume
		// Nothing to consume from this trade
		if tr.Volume <= 0 {
			continue
		}
		// Apply as much as possible from this trade
		consume := tr.Volume
		if consume > remaining {
			consume = remaining
		}

		weightedSum += tr.Price * consume
		usedVolume += consume
	}

	// If no volume was consumed ( e.g. all trades had zero volume) return 0
	if usedVolume == 0 {
		return 0, nil
	}

	return weightedSum / usedVolume, nil
}

// vwapBenchmark is a helper for generating synthetic trade data for
// unit tests or offline diagnostics. It produces a slice of trades that
// simulate a simple market with a given price and constant trade size.
//
// The function can be removed or replaced by more sophisticated libraries
// such as go data generators or embedded CSV fixtures.
func T900x331vwapBenchmark(price float64, volumePerTrade float64, count int) []T900x331Trade {
	trades := make([]T900x331Trade, 0, count)
	for i := 0; i < count; i++ {
		trades = append(trades, T900x331Trade{Price: price, Volume: volumePerTrade})
	}
	return trades
}
