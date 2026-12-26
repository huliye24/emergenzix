package strategy

import (
	"math"
	"strings"
)

// VWAPDistanceCase is a single frozen offline hypothesis (#341), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Value and volume are cumulative quote and base totals at observation. Reversion is a descriptive signed gap, not an execution price.
type VWAPDistanceCase struct {
	Snapshot                         string
	FrozenAt, Available, AsOf        int64
	Known                            bool
	Value, Volume, Close, Exit, Cost float64
}
type VWAPDistanceResult struct{ VWAP, Deviation, ReversionNet float64 }

func (x VWAPDistanceCase) Evaluate() (VWAPDistanceResult, bool) {
	var r VWAPDistanceResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Value, x.Volume, x.Close, x.Exit, x.Cost} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Volume < 1e-12 || x.Value <= 0 || x.Close <= 0 || x.Exit <= 0 || x.Cost < 0 {
		return r, false
	}
	r.VWAP = x.Value / x.Volume
	r.Deviation = x.Close - r.VWAP
	if r.Deviation != 0 {
		r.ReversionNet = math.Copysign(1, -r.Deviation)*(x.Exit-x.Close) - x.Cost
	}
	return r, true
}
