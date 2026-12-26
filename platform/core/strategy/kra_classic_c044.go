package strategy

import (
	"math"
	"strings"
)

// MacroVintageCase is a single frozen offline hypothesis (#354), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Consensus is frozen before first release. Reported and consensus use the same units. Revision vintages are excluded.
type MacroVintageCase struct {
	Snapshot                                        string
	FrozenAt, Available, AsOf                       int64
	Known                                           bool
	Consensus, Published, Scale, ReleaseAt, Revised float64
}
type MacroVintageResult struct{ Surprise, Standardized float64 }

func (x MacroVintageCase) Evaluate() (MacroVintageResult, bool) {
	var r MacroVintageResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Consensus, x.Published, x.Scale, x.ReleaseAt, x.Revised} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Scale < 1e-12 || x.ReleaseAt <= float64(x.FrozenAt) || x.ReleaseAt > float64(x.Available) || x.Revised != 0 {
		return r, false
	}
	r.Surprise = x.Published - x.Consensus
	r.Standardized = r.Surprise / x.Scale
	return r, true
}
