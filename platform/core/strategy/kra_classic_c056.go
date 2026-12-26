package strategy

import (
	"math"
	"strings"
)

// PointFigureStepCase is a single frozen offline hypothesis (#366), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// One completed close per step, grid anchored to last immutable column end. Opposite moves need a full reversal.
type PointFigureStepCase struct {
	Snapshot                                      string
	FrozenAt, Available, AsOf                     int64
	Known                                         bool
	Side, End, Box, Reversal, Close, PriorExtreme float64
}
type PointFigureStepResult struct {
	End, Side, Boxes               float64
	Reversed, Breakout, PriceBreak bool
}

func (x PointFigureStepCase) Evaluate() (PointFigureStepResult, bool) {
	var r PointFigureStepResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Side, x.End, x.Box, x.Reversal, x.Close, x.PriorExtreme} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if math.Abs(x.Side) != 1 || x.End <= 0 || x.Box < 1e-12 || x.Close <= 0 || x.Reversal < 1 || math.Trunc(x.Reversal) != x.Reversal || x.PriorExtreme <= 0 || math.Abs(x.Close-x.End)/x.Box > 1e6 {
		return r, false
	}
	r.End = x.End
	r.Side = x.Side
	move := (x.Close - x.End) * x.Side / x.Box
	if move <= -x.Reversal {
		r.Side = -x.Side
		r.Reversed = true
	}
	if move >= 1 || r.Reversed {
		r.Boxes = math.Floor(math.Abs(move))
		r.End += r.Boxes * x.Box * r.Side
	}
	r.Breakout = r.Side == x.Side && (r.End-x.PriorExtreme)*x.Side > 0
	r.PriceBreak = (x.Close-x.PriorExtreme)*x.Side > 0
	return r, true
}
