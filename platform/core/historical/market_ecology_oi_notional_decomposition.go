package historical

import (
	"errors"
	"math"
)

// OI represents an outstanding interest snapshot for a single contract.
// Quantity is in contract units.
// Price is the marked price in base currency per unit.
// Both must be positive for a valid calculation.
//
// The package assumes a linear, fixed‑multiplier contract; composite
// or back‑of‑book multipliers are treated as UNKNOWN.
//
// The function DecomposeOI calculates the contribution of quantity
// change, price change and their interaction to the overall notional
// change between two snapshots.
// The decomposition follows
// Δ(QP) = P0·ΔQ + Q0·ΔP + ΔQ·ΔP
// where (Q0, P0) are the original snapshot and (Q1, P1) the new one.
//
// Consistency is checked by comparing the total change computed via
// the decomposition with the delta of the implied notional values.

const ME25epsilon = 1e-6 // tolerance for floating point comparison

// DecomposeResult holds the detailed breakdown of an OI notional change.
// Amounts are given in the same units as the input OI.

type ME25DecomposeResult struct {
	DeltaQ      int64   // ΔQ = Q1 - Q0
	DeltaP      float64 // ΔP = P1 - P0
	Interaction float64 // ΔQ * ΔP
	Total       float64 // full decomposition sum
	Consistent  bool    // true if decomposition matches δ(QP)
	Reason      string  // explanation for failures
}

// DecomposeOI calculates the notional decomposition for two
// snapshots of a linear FIXED multiplier contract.
// It returns an error if the data is invalid.
func ME25DecomposeOI(q0, q1 int64, price0, price1 float64) (ME25DecomposeResult, error) {
	// Validate inputs
	if price0 <= 0 || price1 <= 0 {
		return ME25DecomposeResult{Reason: "non‑positive price"}, errors.New("price must be positive")
	}
	if q0 < 0 || q1 < 0 {
		return ME25DecomposeResult{Reason: "negative quantity"}, errors.New("quantity cannot be negative")
	}

	deltaQ := q1 - q0
	deltaP := price1 - price0
	interaction := float64(deltaQ) * deltaP

	total := float64(q0)*deltaP + float64(deltaQ)*price0 + interaction

	notionalDelta := float64(q1)*price1 - float64(q0)*price0

	consistent := math.Abs(notionalDelta-total) <= ME25epsilon

	return ME25DecomposeResult{
		DeltaQ:      deltaQ,
		DeltaP:      deltaP,
		Interaction: interaction,
		Total:       total,
		Consistent:  consistent,
	}, nil
}
