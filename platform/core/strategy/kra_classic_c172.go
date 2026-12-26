package strategy

import (
	"math"
	"strings"
)

// ActivePullbackCase is a single frozen offline hypothesis (#483), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Chronological positive trend, support retest, and subsequent close. Compare the same path without activity filter.
type ActivePullbackCase struct {
	Snapshot                                                                  string
	FrozenAt, Available, AsOf                                                 int64
	Known                                                                     bool
	PriorVolume, Volume, Minimum, Support, PriorHigh, Retest, Close, Momentum float64
}
type ActivePullbackResult struct{ Active, Continued, Failed, MomentumOnly bool }

func (x ActivePullbackCase) Evaluate() (ActivePullbackResult, bool) {
	var r ActivePullbackResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.PriorVolume, x.Volume, x.Minimum, x.Support, x.PriorHigh, x.Retest, x.Close, x.Momentum} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.PriorVolume <= 0 || x.Volume < 0 || x.Minimum <= 1 || x.Support <= 0 || x.PriorHigh <= x.Support || x.Retest <= 0 || x.Close <= 0 {
		return r, false
	}
	r.Active = x.Volume >= x.PriorVolume*x.Minimum
	r.MomentumOnly = x.Momentum > 0
	r.Failed = x.Retest < x.Support || x.Close < x.Support
	r.Continued = r.MomentumOnly && r.Active && !r.Failed && x.Retest < x.PriorHigh && x.Close > x.PriorHigh
	return r, true
}
