package strategy

// KRA Classic C076 – Contract new listing price discovery.
//
// In this minimal offline research primitive we provide a deterministic
// calculation that compares the price of a newly listed contract against
// the underlying asset price.  The logic is intentionally simple so a unit
// test can cover the core behaviour without external data.
//
// The contract definition is intentionally limited – it only keeps the
// identifiers needed for the test.  Real‑world code would retrieve the
// prices from a market data feed.
//
// The public API mirrors other KRA strategy primitives so callers can
// instantiate a contract, validate it, and query whether an arbitrage
// opportunity exists.

import (
	"errors"
	"math"
)

type KRAC076Contract struct {
	Symbol          string
	ListedPrice     float64
	UnderlyingPrice float64
	Threshold       float64
}

// NewContract creates a Contract instance after performing simple
// constraints.  An error is returned if required fields are empty or
// numeric values would lead to nonsensical comparisons.
func KRAC076NewContract(symbol string, listed, underlying, threshold float64) (*KRAC076Contract, error) {
	n := &KRAC076Contract{
		Symbol:          symbol,
		ListedPrice:     listed,
		UnderlyingPrice: underlying,
		Threshold:       threshold,
	}
	if err := n.validate(); err != nil {
		return nil, err
	}
	return n, nil
}

func (c *KRAC076Contract) validate() error {
	if c.Symbol == "" {
		return errors.New("symbol cannot be empty")
	}
	if c.Threshold < 0 {
		return errors.New("threshold cannot be negative")
	}
	return nil
}

// IsArbitrage returns true iff the absolute price difference exceeds
// the configured threshold.
func (c *KRAC076Contract) IsArbitrage() bool {
	diff := math.Abs(c.ListedPrice - c.UnderlyingPrice)
	return diff > c.Threshold
}
