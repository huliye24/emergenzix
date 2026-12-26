package strategy

import (
	"math"
	"strings"
)

// ExtensionFadeCase is a single frozen offline hypothesis (#433), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Measure extension from frozen equilibrium in pre-event scale units. Subsequent retreat cannot change the original label.
type ExtensionFadeCase struct {
	Snapshot                                    string
	FrozenAt, Available, AsOf                   int64
	Known                                       bool
	Equilibrium, Scale, Threshold, First, Later float64
}
type ExtensionFadeResult struct {
	Z                  float64
	Extended, Returned bool
}

func (x ExtensionFadeCase) Evaluate() (ExtensionFadeResult, bool) {
	var r ExtensionFadeResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Equilibrium, x.Scale, x.Threshold, x.First, x.Later} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Equilibrium <= 0 || x.Scale < 1e-12 || x.Threshold <= 0 || x.First <= 0 || x.Later <= 0 {
		return r, false
	}
	r.Z = (x.First - x.Equilibrium) / x.Scale
	r.Extended = math.Abs(r.Z) >= x.Threshold
	r.Returned = r.Extended && math.Abs(x.Later-x.Equilibrium) < math.Abs(x.First-x.Equilibrium)
	return r, true
}
