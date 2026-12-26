package strategy

import (
	"math"
	"strings"
)

// FundingPairCase is a single frozen offline hypothesis (#377), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// One matched contract pair. Credit A and debit B are converted into A units. Known requires matched settlement IDs.
type FundingPairCase struct {
	Snapshot                                                                         string
	FrozenAt, Available, AsOf                                                        int64
	Known                                                                            bool
	CreditA, DebitB, FX, Fees, DelayLoss, FilledA, FilledB, SettlementA, SettlementB float64
}
type FundingPairResult struct {
	Net     float64
	Matched bool
}

func (x FundingPairCase) Evaluate() (FundingPairResult, bool) {
	var r FundingPairResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.CreditA, x.DebitB, x.FX, x.Fees, x.DelayLoss, x.FilledA, x.FilledB, x.SettlementA, x.SettlementB} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.FX < 1e-12 || x.Fees < 0 || x.DelayLoss < 0 || x.FilledA < 0 || x.FilledB < 0 || x.SettlementA != x.SettlementB || x.SettlementA < 1 || x.SettlementA > float64(x.Available) {
		return r, false
	}
	r.Matched = x.FilledA == x.FilledB && x.FilledA > 0
	r.Net = x.CreditA*x.FilledA - x.DebitB*x.FilledB*x.FX - x.Fees - x.DelayLoss
	return r, true
}
