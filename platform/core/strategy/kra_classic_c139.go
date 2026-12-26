package strategy

import (
	"math"
	"strings"
)

// ImpulseDelayCase is a single frozen offline hypothesis (#453), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Closed impulse volume and consolidation width use predeclared thresholds. Delayed fill drives one-unit net results.
type ImpulseDelayCase struct {
	Snapshot                                                                                                   string
	FrozenAt, Available, AsOf                                                                                  int64
	Known                                                                                                      bool
	Return, Minimum, Volume, BaseVolume, Multiple, Width, MaxWidth, Level, BreakClose, DelayedFill, Exit, Cost float64
}
type ImpulseDelayResult struct {
	Confirmed, Failed bool
	Net, DelayCost    float64
}

func (x ImpulseDelayCase) Evaluate() (ImpulseDelayResult, bool) {
	var r ImpulseDelayResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Return, x.Minimum, x.Volume, x.BaseVolume, x.Multiple, x.Width, x.MaxWidth, x.Level, x.BreakClose, x.DelayedFill, x.Exit, x.Cost} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Minimum <= 0 || x.Volume < 0 || x.BaseVolume <= 0 || x.Multiple <= 0 || x.Width < 0 || x.MaxWidth <= 0 || x.Level <= 0 || x.BreakClose <= 0 || x.DelayedFill <= 0 || x.Exit <= 0 || x.Cost < 0 {
		return r, false
	}
	r.Confirmed = x.Return >= x.Minimum && x.Volume >= x.BaseVolume*x.Multiple && x.Width <= x.MaxWidth && x.BreakClose > x.Level
	if r.Confirmed {
		r.Failed = x.Exit <= x.Level
		r.DelayCost = x.DelayedFill - x.BreakClose
		r.Net = x.Exit - x.DelayedFill - x.Cost
	}
	return r, true
}
