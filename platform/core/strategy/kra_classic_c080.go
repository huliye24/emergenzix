package strategy

import "math"

// Position represents a contract position with size (positive for long, negative for short) and average price.
// Size is measured in units of the underlying asset.
// Price is the average entry price per unit.
// The struct is intentionally minimal for unit testing.
// NOTE: The struct is exported because the tests will construct it directly.
// The fields are capitalized to make them public.
// Size can be 0, which represents a neutral position.
// Positive Size means long; negative Size means short.
// The Price field is unused for short positions which are represented by negative size.
// However, it can be used for cost calculation.

type KRAC080Position struct {
	Symbol string
	Size   float64
	Price  float64
}

// ClassicC080 aggregates long and short positions and provides exposure metrics.
// A ClassicC080 implementation is intentionally simple: it just holds slices of positions
// and implements calculated properties.
// The struct is exported so tests can create instances.
// All exported fields start with the "ClassicC080" prefix if required by convention.

// ClassicC080 represents a dynamic exposure strategy for a multi‑leg contract portfolio.
// It is a placeholder implementation for the purposes of offline testing.
type KRAC080ClassicC080 struct {
	Longs  []KRAC080Position
	Shorts []KRAC080Position
}

// NewClassicC080 creates a new strategy with the supplied long and short positions.
func KRAC080NewClassicC080(long, short []KRAC080Position) KRAC080ClassicC080 {
	return KRAC080ClassicC080{Longs: long, Shorts: short}
}

// NetExposure returns the net capital exposure as sum(long size) - sum(abs(short size)).
// Long sizes are taken as is; short sizes are subtracted using their absolute values.
func (c KRAC080ClassicC080) NetExposure() float64 {
	var longSum, shortSum float64
	for _, p := range c.Longs {
		longSum += p.Size
	}
	for _, p := range c.Shorts {
		shortSum += math.Abs(p.Size)
	}
	return longSum - shortSum
}

// GrossExposure is the sum of absolute position sizes.
func (c KRAC080ClassicC080) GrossExposure() float64 {
	var g float64
	for _, p := range c.Longs {
		g += math.Abs(p.Size)
	}
	for _, p := range c.Shorts {
		g += math.Abs(p.Size)
	}
	return g
}

// TotalCost returns the aggregated cost of all positions.
// For long positions, cost = size * price.
// For short positions, cost = -size * price because sizes are negative.
func (c KRAC080ClassicC080) TotalCost() float64 {
	var cost float64
	for _, p := range c.Longs {
		cost += p.Size * p.Price
	}
	for _, p := range c.Shorts {
		cost += p.Size * p.Price
	}
	return cost
}

// ExposureRatio returns the ratio of absolute net exposure to gross exposure.
// A value of 1 means all capital is fully leveraged; 0 is flat.
func (c KRAC080ClassicC080) ExposureRatio() float64 {
	gross := c.GrossExposure()
	if gross == 0 {
		return 0
	}
	return math.Abs(c.NetExposure()) / gross
}

// Equal compares two ClassicC080 instances for equality of all position slices.
func (c KRAC080ClassicC080) Equal(other KRAC080ClassicC080) bool {
	if len(c.Longs) != len(other.Longs) || len(c.Shorts) != len(other.Shorts) {
		return false
	}
	for i, p := range c.Longs {
		op := other.Longs[i]
		if p != op {
			return false
		}
	}
	for i, p := range c.Shorts {
		op := other.Shorts[i]
		if p != op {
			return false
		}
	}
	return true
}
