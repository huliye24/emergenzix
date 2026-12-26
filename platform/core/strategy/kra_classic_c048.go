package strategy

import (
	"math"
	"strings"
)

// LiquidityStressCase is a single frozen offline hypothesis (#359), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Fractional same-window supplied controls are net. Increased slippage applies only to filled notional.
type LiquidityStressCase struct {
	Snapshot                                                                 string
	FrozenAt, Available, AsOf                                                int64
	Known                                                                    bool
	Gross, Exposure, Fee, Slippage, Multiplier, Depth, EqualNet, MomentumNet float64
}
type LiquidityStressResult struct {
	Normal, Stress, VsEqual, VsMomentum float64
	NoFill                              bool
}

func (x LiquidityStressCase) Evaluate() (LiquidityStressResult, bool) {
	var r LiquidityStressResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Gross, x.Exposure, x.Fee, x.Slippage, x.Multiplier, x.Depth, x.EqualNet, x.MomentumNet} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Exposure <= 0 || x.Fee < 0 || x.Slippage < 0 || x.Multiplier < 1 || x.Depth < 0 {
		return r, false
	}
	r.NoFill = x.Depth < x.Exposure
	if !r.NoFill {
		r.Normal = (x.Gross - x.Fee - x.Slippage) * x.Exposure
		r.Stress = r.Normal - x.Exposure*x.Slippage*(x.Multiplier-1)
		r.VsEqual = r.Normal - x.EqualNet
		r.VsMomentum = r.Normal - x.MomentumNet
	}
	return r, true
}
