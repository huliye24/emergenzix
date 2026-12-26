package strategy

import (
	"math"
	"strings"
)

// ConfirmedDivergenceCase is a single frozen offline hypothesis (#468), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Two or three confirmed price and MACD pivots, oldest first. Side +1 denotes peaks, -1 troughs. Price-volume trend uses closed volume.
type ConfirmedDivergenceCase struct {
	Snapshot                                                                       string
	FrozenAt, Available, AsOf                                                      int64
	Known                                                                          bool
	Side, First, Second, Third, M1, M2, M3, ConfirmedAt, PriorClose, Close, Volume float64
}
type ConfirmedDivergenceResult struct {
	Double, Triple bool
	PVTChange      float64
}

func (x ConfirmedDivergenceCase) Evaluate() (ConfirmedDivergenceResult, bool) {
	var r ConfirmedDivergenceResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Side, x.First, x.Second, x.Third, x.M1, x.M2, x.M3, x.ConfirmedAt, x.PriorClose, x.Close, x.Volume} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if math.Abs(x.Side) != 1 || x.First <= 0 || x.Second <= 0 || x.Third <= 0 || x.ConfirmedAt <= 0 || x.ConfirmedAt > float64(x.FrozenAt) || x.PriorClose < 1e-12 || x.Close <= 0 || x.Volume < 0 {
		return r, false
	}
	r.Double = x.Side*(x.Third-x.Second) > 0 && x.Side*(x.M3-x.M2) < 0
	r.Triple = r.Double && x.Side*(x.Second-x.First) > 0 && x.Side*(x.M2-x.M1) < 0
	r.PVTChange = x.Volume * (x.Close - x.PriorClose) / x.PriorClose
	return r, true
}
