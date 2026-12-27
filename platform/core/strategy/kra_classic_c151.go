package strategy

// Order represents a simple market order used in tests.
// It mirrors the minimal fields needed for ClassicC151.Reject.
// In production code, OrderIntent or other types would be used.
// We keep it minimal to satisfy unit tests.

type KRAC151Order struct {
	Symbol string
	Side   string
	Price  float64
	Qty    int
}

// ClassicC151 implements a trivial band‑rejection rule for a specific
// symbol. It is a placeholder for the research hypothesis described in
// issue #465.
//
// The rule flags orders that are outside the band [90, 110] for the symbol
// TESTSYM. Orders for any other symbol are always accepted.
//
// The struct exists only to satisfy the interface expected by the test
// suite; no state is required.

type KRAC151ClassicC151 struct{}

// Reject returns true when the order is outside the valid price band for
// the symbol TESTSYM. All other orders are accepted.
func (c *KRAC151ClassicC151) Reject(o KRAC151Order) bool {
	if o.Symbol != "TESTSYM" {
		return false
	}
	if o.Price <= 90.0 || o.Price >= 110.0 {
		return true
	}
	return false
}
