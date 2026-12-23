package paper

// Trade represents a real trade execution receipt.
// TradeID is assumed to be unique per execution. Duplicate IDs are ignored.
// Symbol denotes the traded asset, e.g. "BTC", "ETH".
// Qty is the quantity of the asset: negative for short, positive for long.
//
// The Loss211C1 function calculates net positions for two currencies based on
// real trade receipts. It removes duplicate trade IDs and only considers the
// first receipt for a given ID.
//
// The function returns a map keyed by symbol with the summed quantity.
// Unknown or empty trade IDs are ignored.
//
// The function is deterministic and side‑effect free.
func Loss211C1(trades []Trade) map[string]float64 {
	net := map[string]float64{}
	seen := map[string]struct{}{}
	for _, t := range trades {
		if t.TradeID == "" {
			// Unknown trade, skip
			continue
		}
		if _, ok := seen[t.TradeID]; ok {
			// Duplicate trade ID, ignore subsequent
			continue
		}
		seen[t.TradeID] = struct{}{}
		net[t.Symbol] += t.Qty
	}
	return net
}

// Trade is exported for test and usage.
type Trade struct {
	TradeID string
	Symbol  string
	Qty     float64
}
