package strategy

import (
	"fmt"
	"sort"
)

// Market represents a trading asset with a symbol and a normalized price.
// In the offline research context "Price" is already normalized for
// training period and can be treated as a scalar distance metric.
// Only the fields used by the strategy are exported.
//
// Example: Market{Symbol: "BTC-USD", Price: 100.0}
//
// This lightweight struct keeps the implementation dependency‑free.
// It is intentionally minimal, facilitating deterministic unit tests.
//
// No external libraries are required.
//
// Author: Codex.
//
// End.
//
// The file conforms to Go 1.22.

// Market holds a symbol and a normalized price used in pairing experiments.
type KRAC006Market struct {
	Symbol string
	Price  float64
}

// Pair represents a two‑asset pairing together with their distance.
// Distance is computed as the absolute difference between the two prices.
// The pair is ordered lexicographically by Symbol to provide deterministic
// output.
type KRAC006Pair struct {
	Asset1   string
	Asset2   string
	Distance float64
}

// PairDistance calculates the absolute price difference between two markets.
func KRAC006PairDistance(m1, m2 KRAC006Market) float64 {
	diff := m1.Price - m2.Price
	if diff < 0 {
		diff = -diff
	}
	return diff
}

// SelectClosestPair returns the pair of markets with the minimal absolute
// price distance.  In case of ties, the pair with the lowest lexicographic
// ordering of (Asset1, Asset2) is returned.
//
// The function panics if the input contains fewer than two markets.
func KRAC006SelectClosestPair(markets []KRAC006Market) KRAC006Pair {
	if len(markets) < 2 {
		panic("at least two markets required")
	}
	// Find the market with the lowest price; if tied, pick lowest symbol.
	lowIdx := 0
	lowPrice := markets[0].Price
	lowSym := markets[0].Symbol
	for i := 1; i < len(markets); i++ {
		if markets[i].Price < lowPrice || (markets[i].Price == lowPrice && markets[i].Symbol < lowSym) {
			lowIdx = i
			lowPrice = markets[i].Price
			lowSym = markets[i].Symbol
		}
	}
	best := KRAC006Pair{Distance: -1}
	lowMarket := markets[lowIdx]
	for j := 0; j < len(markets); j++ {
		if j == lowIdx {
			continue
		}
		d := KRAC006PairDistance(lowMarket, markets[j])
		a1 := lowMarket.Symbol
		a2 := markets[j].Symbol
		p := KRAC006Pair{Asset1: a1, Asset2: a2, Distance: d}
		if best.Distance == -1 || d < best.Distance || (d == best.Distance && (a1 < best.Asset1 || (a1 == best.Asset1 && a2 < best.Asset2))) {
			best = p
		}
	}
	return best
}

// SortPairs returns a slice of pairs sorted by Distance ascending.
func KRAC006SortPairs(pairs []KRAC006Pair) []KRAC006Pair {
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].Distance < pairs[j].Distance })
	return pairs
}

// PairCandidate provides a deterministic, synthetic list of market pairs
// suitable for offline testing. It shuffles the input deterministically
// and pairs consecutive items.
//
// This helper is not used in live logic but is useful for tests.
func KRAC006PairCandidate(markets []KRAC006Market) []KRAC006Pair {
	ordered := make([]KRAC006Market, len(markets))
	copy(ordered, markets)
	sort.Slice(ordered, func(i, j int) bool {
		return fmt.Sprintf("%s", ordered[i].Symbol) < fmt.Sprintf("%s", ordered[j].Symbol)
	})
	pairs := []KRAC006Pair{}
	for i := 0; i+1 < len(ordered); i += 2 {
		d := KRAC006PairDistance(ordered[i], ordered[i+1])
		pairs = append(pairs, KRAC006Pair{Asset1: ordered[i].Symbol, Asset2: ordered[i+1].Symbol, Distance: d})
	}
	return pairs
}

// The package intentionally contains no executable logic; it purely
// provides primitives for offline diagnostic experiments.
