package strategy

import "math"

// C198SpreadProfit encapsulates a single trade's bid/ask spread and associated
// accounting details. The struct is intentionally minimal; it is suitable for
// offline reproducible research because all fields are plain numbers.
//
// Bid is the execution price at which a sell order was filled. Ask is the price
// at which a buy order was filled. For a typical spread trade, Bid > Ask.
// Margin represents the quantity DCHECK(A>0) of the trade.
// Fee is the absolute cost associated with the trade.
//
// Example:
//   t := &C198SpreadProfit{Bid: 100.5, Ask: 99.8, Margin: 10, Fee: 0.3}
//   sign := t.Sign()
//   profit := t.NetProfit()
//   pass := t.WithinThreshold(1.0)
//
// These utilities are deterministic and have no side effects.
// They are deliberately simple, yet express the key concepts of the
// c198 hypothesis: the sign of a spread and whether the resulting net
// profit exceeds a user‑supplied threshold.
//
// The code is intentionally free of imports beyond the standard library to
// keep it minimal and reproducible.

type C198SpreadProfit struct {
	Bid    float64
	Ask    float64
	Margin float64
	Fee    float64
}

// Sign returns +1 when the bid exceeds the ask (positive spread), -1 when
// the ask exceeds the bid (negative spread), and 0 when they are equal.
func (t *C198SpreadProfit) Sign() int {
	if math.Abs(t.Bid-t.Ask) < 1e-12 {
		return 0
	}
	if t.Bid > t.Ask {
		return 1
	}
	return -1
}

// NetProfit computes the realized profit after fees. It assumes the trade
// is executed at the bid for a sell and at the ask for a buy; the margin
// quantity applies to both directions.
func (t *C198SpreadProfit) NetProfit() float64 {
	return (t.Bid-t.Ask)*t.Margin - t.Fee
}

// WithinThreshold indicates whether the net profit has reached or exceeded
// the supplied threshold. The comparison is inclusive: profit >= threshold.
func (t *C198SpreadProfit) WithinThreshold(threshold float64) bool {
	return t.NetProfit() >= threshold
}
