package historical

import (
	"math"
	"math/big"
	"strings"
)

const ME06MaxPairs = 100000

type ME06Market struct{ Asset, Instrument, Venue, Source, DatasetVersion, ReturnUnit string }
type ME06Beta struct {
	Asset, BTC                        ME06Market
	TrainingVersion, BetaVersion      string
	TrainStart, TrainEnd, AvailableAt int64
	Value                             float64
}
type ResidualPlan struct {
	Scope                                               string
	Asset, BTC                                          ME06Market
	Beta                                                ME06Beta
	FrozenAt, Start, Step, Cutoff, MaxAvailabilityDelay int64 // UTC Unix milliseconds; Start is first window open
	Expected                                            int
	Extreme                                             float64
}
type ME06Leg struct {
	Market                  ME06Market
	Start, End, AvailableAt int64
	Known                   bool
	Return                  float64
}
type ResidualPair struct {
	TrainingVersion, BetaVersion string
	Start                        int64
	Asset, BTC                   ME06Leg
}
type ResidualStats struct {
	Scope, Mode, Status                                                                                         string
	Asset, BTC                                                                                                  ME06Market
	TrainingVersion, BetaVersion                                                                                string
	Expected, Valid, MissingRows, Unmatched, MissingAsset, MissingBTC, LateAsset, LateBTC, StaleAsset, StaleBTC int
	Positive, Negative, Zero, Extreme, ExtremePositive, ExtremeNegative                                         int
	BTCUp, BTCDown, BTCZero                                                                                     int
	Mean, Min, Max, RawRMS, ResidualRMS, PositiveMean, NegativeMeanAbs, BTCUpResidualMean, BTCDownResidualMean  float64
	MatchedSummaryKnown, PositiveMeanKnown, NegativeMeanKnown, BTCUpMeanKnown, BTCDownMeanKnown, Defined        bool
}

func me06ID(s string) bool      { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func me06Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func me06Market(m ME06Market) bool {
	if m.ReturnUnit != "NONLEVERAGED_DECIMAL_RETURN" {
		return false
	}
	for _, s := range []string{m.Asset, m.Instrument, m.Venue, m.Source, m.DatasetVersion} {
		if !me06ID(s) {
			return false
		}
	}
	return true
}
func me06Float(r *big.Rat) (float64, bool) {
	v, _ := r.Float64()
	return v, me06Finite(v) && (v != 0 || r.Sign() == 0)
}
func me06Mean(r *big.Rat, n int) (float64, bool) {
	if n <= 0 {
		return 0, false
	}
	return me06Float(new(big.Rat).Quo(r, big.NewRat(int64(n), 1)))
}
func me06RMS(r *big.Rat, n int) (float64, bool) {
	if n <= 0 || r.Sign() < 0 {
		return 0, false
	}
	q := new(big.Rat).Quo(r, big.NewRat(int64(n), 1))
	f := new(big.Float).SetPrec(256).SetRat(q)
	f.Sqrt(f)
	v, _ := f.Float64()
	return v, me06Finite(v) && (v != 0 || q.Sign() == 0)
}

// AssetResiduals consumes a fixed independent training beta receipt and
// aligned synthetic validation returns. It never estimates beta or claims
// market causality, alpha or executable returns. Matched subset summaries
// are explicitly separate from complete validation status. BTC is an
// unhedged self baseline with identical leg identity and values, beta=0.
func AssetResiduals(p ResidualPlan, rows []ResidualPair) (ResidualStats, bool) {
	bad := ResidualStats{Status: "INVALID"}
	b := p.Beta
	if p.Scope != "SYNTHETIC_OFFLINE" || !me06Market(p.Asset) || !me06Market(p.BTC) || p.BTC.Asset != "BTC" || b.Asset != p.Asset || b.BTC != p.BTC || !me06ID(b.TrainingVersion) || !me06ID(b.BetaVersion) || !me06Finite(b.Value) || !me06Finite(p.Extreme) || p.Extreme <= 0 || b.TrainStart <= 0 || b.TrainEnd <= b.TrainStart || b.AvailableAt < b.TrainEnd || p.FrozenAt < b.AvailableAt || p.Start < p.FrozenAt || p.Step <= 0 || p.Cutoff < p.FrozenAt || p.MaxAvailabilityDelay < 0 || p.Expected <= 0 || p.Expected > ME06MaxPairs || len(rows) > p.Expected || int64(p.Expected) > (math.MaxInt64-p.Start)/p.Step {
		return bad, false
	}
	// No overlap between the half-open training and evaluation windows.
	if b.TrainEnd > p.Start {
		return bad, false
	}
	mode := "FROZEN_BETA_RESIDUAL"
	if p.Asset.Asset == "BTC" {
		if p.Asset != p.BTC || b.Value != 0 {
			return bad, false
		}
		mode = "BTC_UNHEDGED_SELF_BASELINE"
	} else if p.Asset.Instrument == p.BTC.Instrument {
		return bad, false
	}
	r := ResidualStats{Scope: p.Scope, Mode: mode, Status: "UNKNOWN_INCOMPLETE_VALIDATION", Asset: p.Asset, BTC: p.BTC, TrainingVersion: b.TrainingVersion, BetaVersion: b.BetaVersion, Expected: p.Expected, MissingRows: p.Expected - len(rows)}
	var sum, rawSq, resSq, pos, neg, up, down big.Rat
	var lo, hi *big.Rat
	beta := new(big.Rat).SetFloat64(b.Value)
	threshold := new(big.Rat).SetFloat64(p.Extreme)
	previous := int64(-1)
	// Result code 0 missing, 1 eligible, 2 late, 3 stale, -1 invalid.
	check := func(l ME06Leg, m ME06Market, start, end int64) int {
		if l.Market != m || l.Start != start || l.End != end {
			return -1
		}
		if !l.Known {
			if l.AvailableAt != 0 || l.Return != 0 {
				return -1
			}
			return 0
		}
		if l.AvailableAt < end {
			return -1
		}
		if l.AvailableAt > p.Cutoff {
			return 2
		}
		if l.AvailableAt-end > p.MaxAvailabilityDelay {
			return 3
		}
		if !me06Finite(l.Return) || l.Return < -1 {
			return -1
		}
		return 1
	}
	for _, x := range rows {
		if x.TrainingVersion != b.TrainingVersion || x.BetaVersion != b.BetaVersion || x.Start < p.Start || x.Start >= p.Start+int64(p.Expected)*p.Step || x.Start <= previous || (x.Start-p.Start)%p.Step != 0 {
			return bad, false
		}
		previous = x.Start
		end := x.Start + p.Step
		ak, bk := check(x.Asset, p.Asset, x.Start, end), check(x.BTC, p.BTC, x.Start, end)
		if ak < 0 || bk < 0 {
			return bad, false
		}
		// A self-BTC pair must name the exact same observation and actual time.
		if mode == "BTC_UNHEDGED_SELF_BASELINE" && (x.Asset.Known != x.BTC.Known || x.Asset.AvailableAt != x.BTC.AvailableAt || ak == 1 && x.Asset.Return != x.BTC.Return) {
			return bad, false
		}
		switch ak {
		case 0:
			r.MissingAsset++
		case 2:
			r.LateAsset++
		case 3:
			r.StaleAsset++
		}
		switch bk {
		case 0:
			r.MissingBTC++
		case 2:
			r.LateBTC++
		case 3:
			r.StaleBTC++
		}
		if ak != 1 || bk != 1 {
			continue
		}
		a := new(big.Rat).SetFloat64(x.Asset.Return)
		market := new(big.Rat).SetFloat64(x.BTC.Return)
		z := new(big.Rat).Sub(a, new(big.Rat).Mul(beta, market))
		if _, ok := me06Float(z); !ok {
			return bad, false
		}
		r.Valid++
		sum.Add(&sum, z)
		rawSq.Add(&rawSq, new(big.Rat).Mul(a, a))
		resSq.Add(&resSq, new(big.Rat).Mul(z, z))
		if lo == nil || z.Cmp(lo) < 0 {
			lo = new(big.Rat).Set(z)
		}
		if hi == nil || z.Cmp(hi) > 0 {
			hi = new(big.Rat).Set(z)
		}
		switch z.Sign() {
		case 1:
			r.Positive++
			pos.Add(&pos, z)
		case -1:
			r.Negative++
			neg.Sub(&neg, z)
		default:
			r.Zero++
		}
		if new(big.Rat).Abs(z).Cmp(threshold) >= 0 {
			r.Extreme++
			if z.Sign() > 0 {
				r.ExtremePositive++
			} else {
				r.ExtremeNegative++
			}
		}
		switch market.Sign() {
		case 1:
			r.BTCUp++
			up.Add(&up, z)
		case -1:
			r.BTCDown++
			down.Add(&down, z)
		default:
			r.BTCZero++
		}
	}
	r.Unmatched = r.Expected - r.Valid
	if r.Valid == 0 {
		return r, true
	}
	var ok bool
	if r.Mean, ok = me06Mean(&sum, r.Valid); !ok {
		return bad, false
	}
	if r.Min, ok = me06Float(lo); !ok {
		return bad, false
	}
	if r.Max, ok = me06Float(hi); !ok {
		return bad, false
	}
	if r.RawRMS, ok = me06RMS(&rawSq, r.Valid); !ok {
		return bad, false
	}
	if r.ResidualRMS, ok = me06RMS(&resSq, r.Valid); !ok {
		return bad, false
	}
	if r.Positive > 0 {
		if r.PositiveMean, ok = me06Mean(&pos, r.Positive); !ok {
			return bad, false
		}
		r.PositiveMeanKnown = true
	}
	if r.Negative > 0 {
		if r.NegativeMeanAbs, ok = me06Mean(&neg, r.Negative); !ok {
			return bad, false
		}
		r.NegativeMeanKnown = true
	}
	if r.BTCUp > 0 {
		if r.BTCUpResidualMean, ok = me06Mean(&up, r.BTCUp); !ok {
			return bad, false
		}
		r.BTCUpMeanKnown = true
	}
	if r.BTCDown > 0 {
		if r.BTCDownResidualMean, ok = me06Mean(&down, r.BTCDown); !ok {
			return bad, false
		}
		r.BTCDownMeanKnown = true
	}
	r.MatchedSummaryKnown = true
	r.Defined = r.Valid == r.Expected && r.Valid >= 2
	if r.Defined {
		r.Status = "COMPLETE_SYNTHETIC_RESIDUAL_DIAGNOSTIC"
	} else if r.Valid < 2 {
		r.Status = "UNKNOWN_INSUFFICIENT_MATCHED_PAIRS"
	}
	return r, true
}
