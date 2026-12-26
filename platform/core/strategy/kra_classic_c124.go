package strategy

import (
	"math"
	"strings"
)

// AnchorAgreementCase is a single frozen offline hypothesis (#434), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Precomputed closed EMA, cumulative quote value and base volume from a fixed anchor. Compare signed labels on a common subsequent net change.
type AnchorAgreementCase struct {
	Snapshot                                       string
	FrozenAt, Available, AsOf                      int64
	Known                                          bool
	Close, EMA, Value, Volume, ForwardChange, Cost float64
}
type AnchorAgreementResult struct{ EMAOnly, AnchorOnly, Joint, EMANet, AnchorNet, JointNet float64 }

func (x AnchorAgreementCase) Evaluate() (AnchorAgreementResult, bool) {
	var r AnchorAgreementResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Close, x.EMA, x.Value, x.Volume, x.ForwardChange, x.Cost} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Close <= 0 || x.EMA <= 0 || x.Value <= 0 || x.Volume < 1e-12 || x.Cost < 0 {
		return r, false
	}
	sign := func(v float64) float64 {
		if v == 0 {
			return 0
		}
		return math.Copysign(1, v)
	}
	r.EMAOnly = sign(x.Close - x.EMA)
	r.AnchorOnly = sign(x.Close - x.Value/x.Volume)
	if r.AnchorOnly == r.EMAOnly {
		r.Joint = r.EMAOnly
	}
	net := func(s float64) float64 { return s*x.ForwardChange - math.Abs(s)*x.Cost }
	r.EMANet = net(r.EMAOnly)
	r.AnchorNet = net(r.AnchorOnly)
	r.JointNet = net(r.Joint)
	return r, true
}
