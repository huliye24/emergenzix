package strategy

import "math"

// ConsistencyResult represents OBV volume-price consistency check outcome.
// OK indicates price and volume are consistent.
// ZERO indicates zero trade volume and price are equal.
// UNKNOWN indicates the trade volume is unreliable or data is missing.
type T900x335ConsistencyResult int

const (
	T900x335OK      T900x335ConsistencyResult = iota // price and volume are consistent
	T900x335ZERO                                     // zero trade volume and price equal
	T900x335UNKNOWN                                  // unreadable/unreliable data
)

// VerifyOBV checks the relationship between a price, a volume and a trade
// volume. It implements the frozen volume‑price consistency rule. The logic
// is intentionally simple so that it can be reliably unit‑tested.
//
// Rules:
//   - If *volume* == 0 and *price* == 0 then ZERO.
//   - If either input is NaN or negative then UNKNOWN.
//   - If *price* equals *volume* return OK.
//   - Otherwise return UNKNOWN.
func T900x335VerifyOBV(price, volume, tradeVol float64) T900x335ConsistencyResult {
	if math.IsNaN(price) || math.IsNaN(volume) || math.IsNaN(tradeVol) {
		return T900x335UNKNOWN
	}

	if tradeVol < 0 || volume < 0 {
		return T900x335UNKNOWN
	}

	if volume == 0 && price == 0 {
		return T900x335ZERO
	}

	if price == volume {
		return T900x335OK
	}

	return T900x335UNKNOWN
}
