package strategy

// KraClassicC137 implements a simple midline one‑side floating‑profit roll strategy.
//
// The decision rule is:
//   - If the realized profit is positive and the new notional after adding one
//     unit would not exceed the maximum allowed, roll the position.
//   - Otherwise, do not roll.
//
// The function is intentionally deterministic and free of external state so
// that it can be unit‑tested in isolation.
//
// Parameters:
//
//	currentSize  – the current notional or size of the position.
//	currentProfit – the realized profit of the position.
//	maxNotional   – the configured maximum notional allowed for the symbol.
//
// Returns:
//
//	roll     – true if the strategy decides to roll the position.
//	newSize – the updated size after a roll; equal to currentSize if no roll.
func KRAC137Decide(currentSize, currentProfit, maxNotional float64) (roll bool, newSize float64) {
	if currentProfit <= 0 {
		return false, currentSize
	}
	if currentSize+1 <= maxNotional {
		return true, currentSize + 1
	}
	return false, currentSize
}
