package strategy

import (
	"math"
	"strings"
)

// GapStopCase is a single frozen offline hypothesis (#404), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Signed long/short losses in quote units. Simulated fill already includes slippage.
type GapStopCase struct {
	Snapshot                                   string
	FrozenAt, Available, AsOf                  int64
	Known                                      bool
	Side, Entry, Trigger, Fill, Quantity, Fees float64
}
type GapStopResult struct{ Planned, Realized, Overrun float64 }

func (x GapStopCase) Evaluate() (GapStopResult, bool) {
	var r GapStopResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Side, x.Entry, x.Trigger, x.Fill, x.Quantity, x.Fees} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if math.Abs(x.Side) != 1 || x.Entry <= 0 || x.Trigger <= 0 || x.Fill <= 0 || x.Quantity <= 0 || x.Fees < 0 || x.Side*(x.Entry-x.Trigger) <= 0 {
		return r, false
	}
	r.Planned = x.Side*(x.Entry-x.Trigger)*x.Quantity + x.Fees
	r.Realized = x.Side*(x.Entry-x.Fill)*x.Quantity + x.Fees
	r.Overrun = math.Max(0, r.Realized-r.Planned)
	return r, true
}
