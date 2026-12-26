package strategy

import (
	"math"
	"strings"
)

// StopOrderingCase is a single frozen offline hypothesis (#409), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Compare observed mark breach and actual simulated fill timestamps. A tie is unresolved. Equity is marked collateral before this price move.
type StopOrderingCase struct {
	Snapshot                                                                     string
	FrozenAt, Available, AsOf                                                    int64
	Known                                                                        bool
	Side, Entry, Mark, Quantity, Equity, Maintenance, Fill, Stop, MarkAt, FillAt float64
}
type StopOrderingResult struct {
	First                   string
	EquityAtMark, NetAtFill float64
}

func (x StopOrderingCase) Evaluate() (StopOrderingResult, bool) {
	var r StopOrderingResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Side, x.Entry, x.Mark, x.Quantity, x.Equity, x.Maintenance, x.Fill, x.Stop, x.MarkAt, x.FillAt} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if math.Abs(x.Side) != 1 || x.Entry <= 0 || x.Mark <= 0 || x.Quantity <= 0 || x.Equity <= 0 || x.Maintenance < 0 || x.Fill <= 0 || x.Stop <= 0 || x.MarkAt < 1 || x.FillAt < 1 || math.Max(x.MarkAt, x.FillAt) > float64(x.Available) || x.Side*(x.Entry-x.Stop) <= 0 || x.Side*(x.Fill-x.Stop) > 0 {
		return r, false
	}
	r.EquityAtMark = x.Equity + x.Quantity*x.Side*(x.Mark-x.Entry)
	r.NetAtFill = x.Quantity * x.Side * (x.Fill - x.Entry)
	r.First = "stop-fill"
	if r.EquityAtMark <= x.Maintenance && x.MarkAt <= x.FillAt {
		if x.MarkAt == x.FillAt {
			return StopOrderingResult{}, false
		}
		r.First = "margin-breach"
	}
	return r, true
}
