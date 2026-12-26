package strategy

import "sync"

// OptionPrice represents the bid and ask prices for an option.
// Fields are exported for test visibility.
type OptionPrice struct {
	Bid float64
	Ask float64
}

// ChainMemory stores historical option chain prices keyed by expiration date and strike.
// It is safe for concurrent use.
type ChainMemory struct {
	mu   sync.RWMutex
	data map[string]map[float64]OptionPrice // date -> strike -> price
}

// NewChainMemory creates a new, empty ChainMemory.
func NewChainMemory() *ChainMemory {
	return &ChainMemory{data: make(map[string]map[float64]OptionPrice)}
}

// Add inserts or updates the price for a given date and strike.
func (c *ChainMemory) Add(date string, strike float64, bid, ask float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.data[date]; !ok {
		c.data[date] = make(map[float64]OptionPrice)
	}
	c.data[date][strike] = OptionPrice{Bid: bid, Ask: ask}
}

// Price retrieves the price for the specified date and strike.
// The boolean indicates whether a price was found.
func (c *ChainMemory) Price(date string, strike float64) (OptionPrice, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	strikes, ok := c.data[date]
	if !ok {
		return OptionPrice{}, false
	}
	p, ok := strikes[strike]
	return p, ok
}
