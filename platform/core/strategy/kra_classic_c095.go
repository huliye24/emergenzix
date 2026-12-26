package strategy

import (
	"math"
	"strings"
)

// StopStreakCase is a single frozen offline hypothesis (#407), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Cumulative used budget (quote units) is monotone, independent of the consecutive count.
type StopStreakCase struct {
	Snapshot                                                       string
	FrozenAt, Available, AsOf                                      int64
	Known                                                          bool
	PreviousUsed, Loss, Budget, PreviousStreak, MaxStreak, Stopped float64
}
type StopStreakResult struct {
	Used, Streak float64
	Pause        bool
}

func (x StopStreakCase) Evaluate() (StopStreakResult, bool) {
	var r StopStreakResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.PreviousUsed, x.Loss, x.Budget, x.PreviousStreak, x.MaxStreak, x.Stopped} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.PreviousUsed < 0 || x.Loss < 0 || x.Budget <= 0 || x.PreviousStreak < 0 || x.MaxStreak < 1 || math.Trunc(x.MaxStreak) != x.MaxStreak || math.Trunc(x.PreviousStreak) != x.PreviousStreak || x.Stopped != 0 && x.Stopped != 1 {
		return r, false
	}
	r.Used = x.PreviousUsed + x.Loss
	if x.Stopped == 1 {
		r.Streak = x.PreviousStreak + 1
	}
	r.Pause = r.Used >= x.Budget || r.Streak >= x.MaxStreak
	return r, true
}
