package strategy

import (
	"math"
	"strings"
)

// SizeControlCase is a single frozen offline hypothesis (#347), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Frozen small-minus-large return spread. Exclude unavailable or illiquid pairs. Quality effect is estimated before validation.
type SizeControlCase struct {
	Snapshot                                                        string
	FrozenAt, Available, AsOf                                       int64
	Known                                                           bool
	Small, Large, QualityGap, Coefficient, Depth, Minimum, Tradable float64
}
type SizeControlResult struct {
	Raw, Adjusted float64
	Excluded      bool
}

func (x SizeControlCase) Evaluate() (SizeControlResult, bool) {
	var r SizeControlResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Small, x.Large, x.QualityGap, x.Coefficient, x.Depth, x.Minimum, x.Tradable} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Depth < 0 || x.Minimum <= 0 || x.Tradable != 0 && x.Tradable != 1 {
		return r, false
	}
	r.Excluded = x.Tradable == 0 || x.Depth < x.Minimum
	if !r.Excluded {
		r.Raw = x.Small - x.Large
		r.Adjusted = r.Raw - x.Coefficient*x.QualityGap
	}
	return r, true
}
