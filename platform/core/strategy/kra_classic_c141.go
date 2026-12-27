package strategy

import "fmt"

// KRAC141 represents the C141 strategy for medium‑short term isolation.
// It holds an identifier and provides a simple Execute method used in
// offline tests. The real trading logic would be more complex and takes
// market data, risk checks, etc. For this exercise we only expose a
// deterministic string output.

type KRAC141 struct {
	ID string
}

// NewKRAC141 returns a new strategy instance with the supplied id.
func KRAC141NewKRAC141(id string) *KRAC141 {
	return &KRAC141{ID: id}
}

// Execute simulates making a decision for a given symbol. The function
// is deterministic and useful for unit tests. It returns a formatted
// string that includes the strategy id and the symbol.
func (k *KRAC141) Execute(symbol string) string {
	return fmt.Sprintf("KRAC141 %s executed on %s", k.ID, symbol)
}
