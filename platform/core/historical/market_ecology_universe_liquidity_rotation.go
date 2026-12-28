package historical

import (
	"errors"
	"math"
)

// R279Trade represents a frozen trade entry from the historical asset pool.
// Member denotes the participant, Currency the traded asset, and Amount the
// nominal quantity (already converted to a homogeneous unit per currency).
// Amount must be a non‑negative finite number.
//
// LiquidityShares calculates a mapping from member to currency share of the
// total liquidity for that currency. Shares are computed as the proportion of
// the member's sum to the total sum per currency. If the total for a
// currency is zero the currency is omitted from the result map. The function
// returns an error if any trade contains an invalid amount.
func LiquidityShares(trades []R279Trade) (map[string]map[string]float64, error) {
	if len(trades) == 0 {
		return map[string]map[string]float64{}, nil
	}

	// Accumulate totals per currency and per member-currency.
	currencyTotal := make(map[string]float64)
	memberCurrTotal := make(map[string]map[string]float64)

	for _, t := range trades {
		// Validate amount.
		if math.IsNaN(t.Amount) || math.IsInf(t.Amount, 0) {
			return nil, errors.New("trade amount must be finite")
		}
		if t.Amount < 0 {
			return nil, errors.New("trade amount cannot be negative")
		}

		currencyTotal[t.Currency] += t.Amount
		if math.IsInf(currencyTotal[t.Currency], 0) || t.Member == "" || t.Currency == "" {
			return nil, errors.New("invalid trade total or identity")
		}

		if memberCurrTotal[t.Member] == nil {
			memberCurrTotal[t.Member] = make(map[string]float64)
		}
		memberCurrTotal[t.Member][t.Currency] += t.Amount
	}

	// Compute shares.
	shares := make(map[string]map[string]float64)

	for member, currMap := range memberCurrTotal {
		for curr, mAmt := range currMap {
			total := currencyTotal[curr]
			if total == 0 {
				// Skip currencies with zero total to avoid division by zero.
				continue
			}
			share := mAmt / total
			if shares[member] == nil {
				shares[member] = make(map[string]float64)
			}
			shares[member][curr] = share
		}
	}

	return shares, nil
}

// R279Trade represents a frozen historical trade for liquidity calculations.
// The struct is defined after the function to avoid circular imports.
// Keeping it here rather than in a shared package keeps the function fully
// self‑contained for this task.
//
// If a richer data structure is required in the future it can be moved.
type R279Trade struct {
	Member   string
	Currency string
	Amount   float64
}

// End of file
