package strategy

import (
	"math"
	"strings"
)

// StructureCloseCase is a single frozen offline hypothesis (#424), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Two consecutive completed closes must confirm the same frozen range classification.
type StructureCloseCase struct {
	Snapshot                  string
	FrozenAt, Available, AsOf int64
	Known                     bool
	High, Low, First, Second  float64
}
type StructureCloseResult struct{ State string }

func (x StructureCloseCase) Evaluate() (StructureCloseResult, bool) {
	var r StructureCloseResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.High, x.Low, x.First, x.Second} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.High <= x.Low || x.Low <= 0 || x.First <= 0 || x.Second <= 0 {
		return r, false
	}
	switch {
	case x.First > x.High && x.Second > x.High:
		r.State = "up"
	case x.First < x.Low && x.Second < x.Low:
		r.State = "down"
	case x.First >= x.Low && x.First <= x.High && x.Second >= x.Low && x.Second <= x.High:
		r.State = "balance"
	default:
		return r, false
	}
	return r, true
}
