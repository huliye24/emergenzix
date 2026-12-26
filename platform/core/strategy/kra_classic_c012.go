package strategy

import (
	"math"
	"strings"
)

// KeltnerStepCase is a single frozen offline hypothesis (#325), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Prior EMA/ATR and prior comparison bands are frozen. Wilder smoothing uses a separate coefficient. Current candle is closed.
type KeltnerStepCase struct {
	Snapshot                                                                                     string
	FrozenAt, Available, AsOf                                                                    int64
	Known                                                                                        bool
	PriorEMA, PriorATR, Alpha, Smooth, Multiple, Previous, High, Low, Close, Donchian, Bollinger float64
}
type KeltnerStepResult struct {
	EMA, ATR, Upper, Lower         float64
	Above, VsDonchian, VsBollinger bool
}

func (x KeltnerStepCase) Evaluate() (KeltnerStepResult, bool) {
	var r KeltnerStepResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.PriorEMA, x.PriorATR, x.Alpha, x.Smooth, x.Multiple, x.Previous, x.High, x.Low, x.Close, x.Donchian, x.Bollinger} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.PriorEMA <= 0 || x.PriorATR <= 0 || x.Alpha <= 0 || x.Alpha > 1 || x.Smooth <= 0 || x.Smooth > 1 || x.Multiple <= 0 || x.Previous <= 0 || x.Low <= 0 || x.Low > x.Close || x.Close > x.High || x.Donchian <= 0 || x.Bollinger <= 0 {
		return r, false
	}
	tr := math.Max(x.High, x.Previous) - math.Min(x.Low, x.Previous)
	r.EMA = x.PriorEMA + x.Alpha*(x.Close-x.PriorEMA)
	r.ATR = x.PriorATR + x.Smooth*(tr-x.PriorATR)
	r.Upper = r.EMA + x.Multiple*r.ATR
	r.Lower = r.EMA - x.Multiple*r.ATR
	r.Above = x.Close > r.Upper
	r.VsDonchian = x.Close > x.Donchian
	r.VsBollinger = x.Close > x.Bollinger
	return r, true
}
