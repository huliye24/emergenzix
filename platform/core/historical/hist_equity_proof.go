package historical

import (
	"errors"
	"fmt"
)

// ProofTrade represents a single market action. Side should be "buy" or "sell".
// Quantity is in units, Price is per unit. All values must be positive.
// For a buy trade, cash is spent; for a sell trade, cash is received.
// The net position is incremented for buys and decremented for sells.
// The ProofTrade type is intentionally simple to keep the proof logic self‑contained.
// See docs/T129_HIST_REPLAY_CONTRACT.md for the historical replay contract.
//
// The historical replay contract expects a NO‑LEVERAGE scenario so the cash
// balance at the end is simply initial cash plus or minus trade costs and
// fees, with no margin or borrowing.

type ProofTrade struct {
	Side     string  // "buy" or "sell"
	Quantity float64 // units traded
	Price    float64 // unit price
}

// VerifyEquity validates a sequence of trades and fees against an initial cash
// balance. It computes the final cash balance assuming all positions are fully
// closed. It rejects sell actions that exceed the cumulative buy volume, as
// well as any remaining open positions at the end of the series. Fees are
// summed and subtracted from the cash balance.
//
// Examples of valid and invalid series are illustrated in hist_equity_proof_test.
func VerifyEquity(initialCash float64, trades []ProofTrade, fees []float64) (finalCash float64, err error) {
	const eps = 1e-9

	finalCash = initialCash
	var pos float64

	for idx, tg := range trades {
		if tg.Quantity <= 0 {
			return 0, fmt.Errorf("trade %d: quantity must be positive", idx+1)
		}
		if tg.Price <= 0 {
			return 0, fmt.Errorf("trade %d: price must be positive", idx+1)
		}
		switch tg.Side {
		case "buy":
			finalCash -= tg.Price * tg.Quantity
			pos += tg.Quantity
		case "sell":
			finalCash += tg.Price * tg.Quantity
			pos -= tg.Quantity
		default:
			return 0, fmt.Errorf("trade %d: unknown side %q", idx+1, tg.Side)
		}
	}

	for i, f := range fees {
		if f < 0 {
			return 0, fmt.Errorf("fee %d: negative fee %g", i+1, f)
		}
		finalCash -= f
	}

	if pos > eps {
		return 0, errors.New("unclosed position remaining after all trades")
	}
	if pos < -eps {
		return 0, errors.New("sell volume exceeded purchased volume")
	}

	return finalCash, nil
}

// Helper type for test convenience to convert numeric literals to trades.
func NewProofTrade(side string, qty, price float64) ProofTrade {
	return ProofTrade{Side: side, Quantity: qty, Price: price}
}
