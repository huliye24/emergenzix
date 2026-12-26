package strategy

import (
	"math"
	"strings"
)

// MirrorPyramidCase is a single frozen offline hypothesis (#396), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Prices and N are in quote units. Side is +1 or -1. Only profitable movement can unlock another hypothetical unit.
type MirrorPyramidCase struct {
	Snapshot                                  string
	FrozenAt, Available, AsOf                 int64
	Known                                     bool
	Side, Entry, Close, N, Step, Units, Limit float64
}
type MirrorPyramidResult struct {
	FavorableN float64
	Eligible   bool
}

func (x MirrorPyramidCase) Evaluate() (MirrorPyramidResult, bool) {
	var r MirrorPyramidResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Side, x.Entry, x.Close, x.N, x.Step, x.Units, x.Limit} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if math.Abs(x.Side) != 1 || x.Entry <= 0 || x.Close <= 0 || x.N < 1e-12 || x.Step <= 0 || x.Units < 1 || x.Limit < x.Units || x.Units != math.Trunc(x.Units) || x.Limit != math.Trunc(x.Limit) {
		return r, false
	}
	r.FavorableN = x.Side * (x.Close - x.Entry) / x.N
	r.Eligible = r.FavorableN >= x.Step && x.Units < x.Limit
	return r, true
}
