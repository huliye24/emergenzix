package strategy

import (
	"math"
	"strings"
)

// CarryBasisCase is a single frozen offline hypothesis (#324), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Long spot and short future, one paired unit. Costs include financing, fees and slippage. Funding is signed.
type CarryBasisCase struct {
	Snapshot                                                                                     string
	FrozenAt, Available, AsOf                                                                    int64
	Known                                                                                        bool
	SpotIn, FutureIn, SpotOut, FutureOut, Funding, Financing, Fees, Slippage, SpotQty, FutureQty float64
}
type CarryBasisResult struct {
	BasisChange, Net, Unhedged float64
	Paired                     bool
}

func (x CarryBasisCase) Evaluate() (CarryBasisResult, bool) {
	var r CarryBasisResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.SpotIn, x.FutureIn, x.SpotOut, x.FutureOut, x.Funding, x.Financing, x.Fees, x.Slippage, x.SpotQty, x.FutureQty} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if math.Min(math.Min(x.SpotIn, x.FutureIn), math.Min(x.SpotOut, x.FutureOut)) <= 0 || x.Financing < 0 || x.Fees < 0 || x.Slippage < 0 || x.SpotQty < 0 || x.FutureQty < 0 {
		return r, false
	}
	r.BasisChange = (x.FutureIn - x.SpotIn) - (x.FutureOut - x.SpotOut)
	r.Unhedged = x.SpotQty - x.FutureQty
	r.Paired = r.Unhedged == 0 && x.SpotQty > 0
	r.Net = (x.SpotOut-x.SpotIn)*x.SpotQty + (x.FutureIn-x.FutureOut)*x.FutureQty + x.Funding - x.Financing - x.Fees - x.Slippage
	return r, true
}
