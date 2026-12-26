package strategy

import (
	"math"
	"strings"
)

// ExposureBoundCase is a single frozen offline hypothesis (#451), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Pre/post gross notionals in a common quote currency include all positions. The bound stays frozen.
type ExposureBoundCase struct {
	Snapshot                           string
	FrozenAt, Available, AsOf          int64
	Known                              bool
	Before, After, Equity, Cost, Bound float64
}
type ExposureBoundResult struct {
	Prior, Proposed float64
	Rejected        bool
}

func (x ExposureBoundCase) Evaluate() (ExposureBoundResult, bool) {
	var r ExposureBoundResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Before, x.After, x.Equity, x.Cost, x.Bound} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Before < 0 || x.After < 0 || x.Cost < 0 || x.Equity-x.Cost < 1e-12 || x.Bound <= 0 {
		return r, false
	}
	r.Prior = x.Before / x.Equity
	r.Proposed = x.After / (x.Equity - x.Cost)
	r.Rejected = r.Proposed > x.Bound
	return r, true
}
