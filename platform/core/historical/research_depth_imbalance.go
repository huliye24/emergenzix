package historical

import (
	"errors"
	"math"
	"strconv"
)

// DepthLevel represents a single order book level.
// Price must be a strictly positive finite number.
// Size must be a non‑negative finite number.
// For bids, prices are sorted in descending order.
// For asks, prices are sorted in ascending order.
// No two levels on the same side may have the same price.
type DepthLevel struct {
	Price float64
	Size  float64
}

// ImbalanceProfile holds the cumulative size at a specific depth cutoff
// and the relative imbalance between the two sides.
// Imbalance is a fraction in the range [-1,1] where 0 indicates
// perfectly balanced cumulative size between bids and asks.
// Negative values indicate ask‑dominance.
// Positive values indicate bid‑dominance.
// If the total cumulative size is zero, imbalance is undefined and ComputeProfiles returns an error.
// The Level field is the 1‑based cutoff index.
type ImbalanceProfile struct {
	Level     int
	BidSize   float64
	AskSize   float64
	Imbalance float64
}

// ComputeProfiles validates the provided depth data and cutoffs and
// returns a slice of ImbalanceProfile values. The cutoffs slice must
// be strictly increasing and each entry must not exceed the number
// of levels available on either side. The function returns an error
// if any of the input assumptions are violated.
func ComputeProfiles(bidLevels, askLevels []DepthLevel, cutoffs []int) ([]ImbalanceProfile, error) {
	if len(cutoffs) == 0 {
		return nil, errors.New("no cutoffs provided")
	}
	// validation helper
	validateLevels := func(levels []DepthLevel, ascending bool) error {
		if len(levels) == 0 {
			return errors.New("no levels provided")
		}
		seen := make(map[float64]struct{}, len(levels))
		for i, l := range levels {
			if math.IsInf(l.Price, 0) || math.IsNaN(l.Price) || l.Price <= 0 {
				return errors.New("invalid price on level " + strconv.Itoa(i))
			}
			if math.IsInf(l.Size, 0) || math.IsNaN(l.Size) || l.Size < 0 {
				return errors.New("invalid size on level " + strconv.Itoa(i))
			}
			if _, ok := seen[l.Price]; ok {
				return errors.New("duplicate price at level " + strconv.Itoa(i))
			}
			seen[l.Price] = struct{}{}
			if i > 0 {
				if ascending {
					if !(l.Price > levels[i-1].Price) {
						return errors.New("ask levels not ascending")
					}
				} else {
					if !(l.Price < levels[i-1].Price) {
						return errors.New("bid levels not descending")
					}
				}
			}
		}
		return nil
	}

	if err := validateLevels(bidLevels, false); err != nil {
		return nil, err
	}
	if err := validateLevels(askLevels, true); err != nil {
		return nil, err
	}
	// ensure no cross
	if bidLevels[0].Price >= askLevels[0].Price {
		return nil, errors.New("bid top crosses ask top")
	}
	// validate cutoffs
	last := 0
	for i, c := range cutoffs {
		if c <= last {
			return nil, errors.New("cutoffs not strictly increasing at position " + strconv.Itoa(i))
		}
		if c > len(bidLevels) {
			return nil, errors.New("cutoff exceeds bid levels")
		}
		if c > len(askLevels) {
			return nil, errors.New("cutoff exceeds ask levels")
		}
		last = c
	}

	// compute cumulative sums once
	cumBid := make([]float64, len(bidLevels)+1)
	for i, l := range bidLevels {
		cumBid[i+1] = cumBid[i] + l.Size
		if math.IsInf(cumBid[i+1], 0) || math.IsNaN(cumBid[i+1]) {
			return nil, errors.New("cumulative bid size overflow or NaN")
		}
	}
	cumAsk := make([]float64, len(askLevels)+1)
	for i, l := range askLevels {
		cumAsk[i+1] = cumAsk[i] + l.Size
		if math.IsInf(cumAsk[i+1], 0) || math.IsNaN(cumAsk[i+1]) {
			return nil, errors.New("cumulative ask size overflow or NaN")
		}
	}

	profiles := make([]ImbalanceProfile, len(cutoffs))
	for i, c := range cutoffs {
		bid := cumBid[c]
		ask := cumAsk[c]
		total := bid + ask
		if total == 0 {
			return nil, errors.New("zero total cumulative depth: imbalance undefined")
		}
		imb := (bid - ask) / total
		profiles[i] = ImbalanceProfile{Level: c, BidSize: bid, AskSize: ask, Imbalance: imb}
	}
	return profiles, nil
}

// Helper functions to compare floats
func floatAlmostEqual(a, b, epsilon float64) bool {
	if a == b {
		return true
	}
	diff := math.Abs(a - b)
	// use relative tolerance
	if a != 0 && diff/math.Abs(a) > epsilon {
		return false
	}
	if b != 0 && diff/math.Abs(b) > epsilon {
		return false
	}
	return diff <= epsilon
}

// EqualProfiles compares two slices of ImbalanceProfile for approximate equality.
func EqualProfiles(a, b []ImbalanceProfile) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Level != b[i].Level || !floatAlmostEqual(a[i].BidSize, b[i].BidSize, 1e-9) || !floatAlmostEqual(a[i].AskSize, b[i].AskSize, 1e-9) || !floatAlmostEqual(a[i].Imbalance, b[i].Imbalance, 1e-9) {
			return false
		}
	}
	return true
}
