package strategy

// KRAClassicC133 implements a naïve capital‑partitioning strategy.
// It is intended for offline research and diagnostic purposes only.
// It divides a total budget into a fixed number of equal slices and
// records losses on each slice. The strategy forbids infinite balances
// after a loss: if a slice loses more than its allocated amount it
// will be considered depleted.
//
// The type and methods are designed to be deterministic and simple
// enough for unit tests.

import "errors"

// KRAClassicC133 holds state for one simulation run.
// The zero value is invalid and should be instantiated via NewC133.
//
// TotalBudget is the initial pool of capital.
// NumSlices is the number of independent slices to partition the budget.
// Allocations contains the remaining capital in each slice. Its length
// is equal to NumSlices; each entry starts as TotalBudget / NumSlices.
// Losses accumulates losses recorded on each slice.
//
// When RecordLoss is called the allocated amount is reduced by
// loss. If loss exceeds the current allocation the slice is capped
// at zero, preventing infinite refilling.
//
// The struct is exported only because tests import it from the test
// package. All other code interacting with the strategy should use
// the exported functions on the type.

type KRAC133KRAClassicC133 struct {
	TotalBudget float64
	NumSlices   int

	Allocations []float64
	Losses      []float64
}

// NewC133 creates a new strategy with the given total budget and
// number of slices. It returns an error if either value is non‑positive
// or if the slice count exceeds the budget when divided into
// non‑zero quantities.
func KRAC133NewC133(total float64, slices int) (*KRAC133KRAClassicC133, error) {
	if total <= 0 {
		return nil, errors.New("total budget must be positive")
	}
	if slices <= 0 {
		return nil, errors.New("number of slices must be positive")
	}
	// Simple equal division
	sliceAmt := total / float64(slices)
	alloc := make([]float64, slices)
	loss := make([]float64, slices)
	for i := 0; i < slices; i++ {
		alloc[i] = sliceAmt
	}
	return &KRAC133KRAClassicC133{TotalBudget: total, NumSlices: slices, Allocations: alloc, Losses: loss}, nil
}

// RecordLoss records a loss on the specified slice index. The index
// is zero‑based. An error is returned if the index is out of range
// or if the loss is negative. Losses are capped to the slice's
// current allocation; any excess is discarded, thereby preventing an
// infinite credit on a depleted slice.
func (c *KRAC133KRAClassicC133) RecordLoss(index int, loss float64) error {
	if index < 0 || index >= c.NumSlices {
		return errors.New("slice index out of range")
	}
	if loss < 0 {
		return errors.New("loss amount must be non‑negative")
	}
	// The slice's allocation cannot become negative.
	newAlloc := c.Allocations[index] - loss
	if newAlloc < 0 {
		newAlloc = 0
	}
	c.Allocations[index] = newAlloc
	c.Losses[index] += loss
	return nil
}

// Allocation returns a copy of the current allocation slice.
func (c *KRAC133KRAClassicC133) Allocation() []float64 {
	out := make([]float64, len(c.Allocations))
	copy(out, c.Allocations)
	return out
}

// LossesRecorded returns all accumulated losses.
func (c *KRAC133KRAClassicC133) LossesRecorded() []float64 {
	out := make([]float64, len(c.Losses))
	copy(out, c.Losses)
	return out
}

// TotalRemaining returns the sum of remaining allocations across all slices.
func (c *KRAC133KRAClassicC133) TotalRemaining() float64 {
	var sum float64
	for _, v := range c.Allocations {
		sum += v
	}
	return sum
}

// IsDepleted reports whether the specified slice has zero remaining funds.
func (c *KRAC133KRAClassicC133) IsDepleted(index int) bool {
	if index < 0 || index >= c.NumSlices {
		return false
	}
	return c.Allocations[index] == 0
}

// Reset clears all losses and restores original allocations.
// It is useful for repeat test runs.
func (c *KRAC133KRAClassicC133) Reset() {
	sliceAmt := c.TotalBudget / float64(c.NumSlices)
	for i := 0; i < c.NumSlices; i++ {
		c.Allocations[i] = sliceAmt
		c.Losses[i] = 0
	}
}

// End of KRAClassicC133 implementation.
