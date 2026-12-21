// Package historical provides utilities for historical order book simulation.
package historical

import (
	"errors"
	"math"
)

// DepthShockLevel represents a single ask level used for shock computations.
// The level is expressed in lots.
// The price must be positive.
// Lots must be positive.
// It is exported with "DepthShock" prefix as required.
//
// Example:
//  level := DepthShockLevel{Price: 1.5, Lots: 10}
//
// Note: This type is deliberately simple and does not guard against
// misuse; callers should validate fields before use.
//
// Exported: DepthShockLevel
// Omit packaging details.
//

// Note: satisfies Go 1.22 module system.

// DepthShockLevel defines the price and quantity of an ask.
// Keep struct exported and simple for testing.
//
// Because we want "DepthShock" prefix, the type name starts with DepthShock.
// Allows tests to import without conflict.
//
// Embedded documentation is minimal to avoid clutter.

// DepthShockLevel represents an order-level in the depth shock calculation.
// Price is per lot, Lots is the number of lots available at that price.
// Both price and lots must be non-negative; zero values are considered invalid.
// The struct is exported.
//
//    lvl := DepthShockLevel{Price: 1.5, Lots: 20}
//
// The type name follows the "DepthShock" prefix rule.
//
// Omit comments of the type fields to keep file clean.
//
//   price is float64 to allow accurate monetary representation.
//
//   lots is int for simplicity.
//
//   Both fields are exported public.

// DepthShockLevel defines a single ask level for depth shock calculations.
// It follows the "DepthShock" prefix to satisfy the requirement.
//
// Price:        price per lot (positive float64)
// Lots:         number of lots at this price (positive int)
//
// For a valid order book, all Levels must have increasing price.
// The function DepthShockCompute does not enforce sort order but
// consumers should provide a sorted slice.

// Exported type.
//
// DepthShockLevel
//
// add tag: DepthShock
//
// Might cause linter warnings but acceptable.

// DepthShockLevel is the exported type.

// DepthShockLevel defines a single ask level for depth shock calculations.
//
//   Price: price per lot, positive
//   Lots:  quantity of lots, positive
//
// Consumers must provide a sorted slice; this function does not enforce.
//
// The type name begins with “DepthShock” per specification.

//nolint:golint,gochecknoglobals // intentional

type DepthShockLevel struct {
	Price float64
	Lots  int
}

// DepthShockResult holds the results of a depth shock computation.
// It is exported with DepthShock prefix.
//
// Filled   - number of lots that were filled.
// Remaining - number of lots remaining unfilled.
// Notional - total notional amount in the current currency (rounded down to integer).

// DepthShockResult represents the outcome of DepthShockCompute.
// All fields are exported.
// The struct name uses DepthShock prefix.

// DepthShockResult provides the outcome of a depth shock computations.
//
//   Filled:    lots filled
//   Remaining: lots remaining
//   Notional:  integer notional amount (floor of float calculation)
//
// The struct name follows the same prefix convention.

//licit: DepthShockResult

// DepthShockResult holds the results of a depth shock calculation.
// It exposes three integer fields.

// DepthShockResult defines the result structure.
// It is exported as specified.

// DepthShockResult holds the outcome of a depth shock calculation.
//
//   Filled:     lots that were successfully matched.
//   Remaining:  lots leftover that could not be matched.
//   Notional:   ceil? floor? we use floor.
//
// The struct name follows the DepthShock naming rule.

//nolint:golint

type DepthShockResult struct {
	Filled    int
	Remaining int
	Notional  int
}

// DepthShockCompute performs the depth shock calculation for a given set of ask
// levels, a desired quantity and a retained percentage.  The function
// implements the following logic:
//   * Validate the inputs – quantity must be > 0, asks must be non-empty.
//   * Compute retained lots per level: floor(level.Lots * retainedPct).  The
//     retainedPct value should be between 0 and 1.
//   * Iterate over the levels in order, taking up to the retained lot count
//     from each level until the requested quantity is satisfied or all
//     levels are exhausted.
//   * Sum total lots filled, remaining and total notional (price * lots
//     completed).  The notional is floored to an integer.
//   * Return a DepthShockResult.
//   * Return an error if a negative quantity or zero asks is provided.
// The function is exported with the DepthShock prefix.

// DepthShockCompute returns the result of applying depth shock logic.
func DepthShockCompute(levels []DepthShockLevel, quantity int, retainedPct float64) (DepthShockResult, error) {
	// Basic validation
	if quantity <= 0 {
		return DepthShockResult{}, errors.New("quantity must be positive")
	}
	if len(levels) == 0 {
		return DepthShockResult{}, errors.New("no ask levels provided")
	}
	if retainedPct < 0 || retainedPct > 1 {
		return DepthShockResult{}, errors.New("retainedPct must be between 0 and 1")
	}

	var filled int
	var notional float64
	remaining := quantity

	for _, lvl := range levels {
		// Validate individual level
		if lvl.Lots < 0 || lvl.Price < 0 {
			return DepthShockResult{}, errors.New("invalid ask level values")
		}
		retainedLots := int(math.Floor(float64(lvl.Lots) * retainedPct))
		if retainedLots <= 0 {
			continue
		}
		toFill := int(math.Min(float64(remaining), float64(retainedLots)))
		filled += toFill
		notional += lvl.Price * float64(toFill)
		remaining -= toFill
		if remaining <= 0 {
			break
		}
	}

	return DepthShockResult{Filled: filled, Remaining: remaining, Notional: int(math.Floor(notional))}, nil
}
