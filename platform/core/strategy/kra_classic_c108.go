package strategy

import (
	"math"
	"strings"
)

// ReentryPathCase is a single frozen offline hypothesis (#418), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Consecutive, non-overlapping net PnL after all costs in quote units. Cooldown skips the first opportunity.
type ReentryPathCase struct {
	Snapshot                  string
	FrozenAt, Available, AsOf int64
	Known                     bool
	First, Second, Third      float64
}
type ReentryPathResult struct {
	Immediate, Cooldown, Stopped float64
	Losses                       int
}

func (x ReentryPathCase) Evaluate() (ReentryPathResult, bool) {
	var r ReentryPathResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.First, x.Second, x.Third} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.First >= 0 {
		return r, false
	}
	r.Immediate = x.First + x.Second + x.Third
	r.Cooldown = x.Second + x.Third
	for _, a := range []float64{x.First, x.Second, x.Third} {
		if a < 0 {
			r.Losses++
		}
	}
	return r, true
}
