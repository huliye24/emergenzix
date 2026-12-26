package strategy

import (
	"math"
	"strings"
)

// FrozenBetaCase is a single frozen offline hypothesis (#345), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Frozen hedge beta and subsequent validation returns are dimensionless. Financing and paired costs are fractions of capital.
type FrozenBetaCase struct {
	Snapshot                                                             string
	FrozenAt, Available, AsOf                                            int64
	Known                                                                bool
	TrainEnd, TestStart, Hedge, AssetReturn, IndexReturn, Finance, Costs float64
}
type FrozenBetaResult struct{ Net, ResidualReturn float64 }

func (x FrozenBetaCase) Evaluate() (FrozenBetaResult, bool) {
	var r FrozenBetaResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.TrainEnd, x.TestStart, x.Hedge, x.AssetReturn, x.IndexReturn, x.Finance, x.Costs} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.TrainEnd <= 0 || x.TrainEnd >= x.TestStart || x.TestStart > float64(x.Available) || x.TrainEnd > float64(x.FrozenAt) || x.Finance < 0 || x.Costs < 0 {
		return r, false
	}
	r.Net = x.AssetReturn - x.Hedge*x.IndexReturn - x.Finance - x.Costs
	r.ResidualReturn = x.AssetReturn - x.Hedge*x.IndexReturn
	return r, true
}
