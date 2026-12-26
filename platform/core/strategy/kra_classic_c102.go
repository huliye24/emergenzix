package strategy

import (
	"math"
	"strings"
)

// EquityAttributionCase is a single frozen offline hypothesis (#416), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Reconcile quote-unit account change. Realized PnL is gross, funding signed. Deposits cannot count as performance.
type EquityAttributionCase struct {
	Snapshot                                                                                    string
	FrozenAt, Available, AsOf                                                                   int64
	Known                                                                                       bool
	Start, End, Deposits, Withdrawals, Funding, Fees, GrossRealized, UnrealizedDelta, Tolerance float64
}
type EquityAttributionResult struct {
	NetTrading, Unexplained float64
	Balanced                bool
}

func (x EquityAttributionCase) Evaluate() (EquityAttributionResult, bool) {
	var r EquityAttributionResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Start, x.End, x.Deposits, x.Withdrawals, x.Funding, x.Fees, x.GrossRealized, x.UnrealizedDelta, x.Tolerance} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Start <= 0 || x.Deposits < 0 || x.Withdrawals < 0 || x.Fees < 0 || x.Tolerance < 0 {
		return r, false
	}
	r.NetTrading = x.GrossRealized + x.Funding - x.Fees + x.UnrealizedDelta
	r.Unexplained = x.End - x.Start - x.Deposits + x.Withdrawals - r.NetTrading
	r.Balanced = math.Abs(r.Unexplained) <= x.Tolerance
	return r, true
}
