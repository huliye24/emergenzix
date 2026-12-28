package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strings"
	"unicode"
	"unicode/utf8"
)

const ME271Max = 4096
const ME271MaxLogReturn = 1e6

type ME271Identity struct{ Scope, Dataset, Version, Source, Asset, Venue, Instrument, State, ReturnUnit, TimeUnit string }
type ME271Plan struct {
	Identity                                                                           ME271Identity
	TrainingStart, TrainingEnd, ThresholdAvailableAt, FrozenAt, FirstEnd, Step, Cutoff int64
	Expected                                                                           int
	PositiveThreshold, NegativeThreshold                                               float64
}
type ME271Observation struct {
	Identity         ME271Identity
	PlanSHA          string
	End, AvailableAt int64
	Known            bool
	LogReturn        float64
}
type ME271Report struct {
	Identity                                                                                                                                 ME271Identity
	PlanSHA                                                                                                                                  string
	Cutoff, TimeScale                                                                                                                        int64
	Expected, Due, NotDue, Known, Missing, Positive, Negative, Zero, TailPositive, TailNegative                                              int
	MetricsKnown, FullProfileKnown                                                                                                           bool
	PositiveSemivariance, NegativeSemivariance, PositiveTailFrequency, NegativeTailFrequency, PositiveCountFrequency, NegativeCountFrequency string
	Status                                                                                                                                   string
	ActualVerified, TradingPermitted                                                                                                         bool
}

func me271ID(s string) bool {
	return s != "" && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && strings.IndexFunc(s, unicode.IsControl) < 0
}
func me271Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) <= ME271MaxLogReturn
}
func ME271PlanSHA(p ME271Plan) string {
	id := p.Identity
	if id.Scope != "SYNTHETIC_ENGINEERING" || id.ReturnUnit != "NATURAL_LOG_RETURN" || id.TimeUnit != "UTC_UNIX_MS" || !me271ID(id.Dataset) || !me271ID(id.Version) || !me271ID(id.Source) || !me271ID(id.Asset) || !me271ID(id.Venue) || !me271ID(id.Instrument) || !me271ID(id.State) || p.TrainingStart <= 0 || p.TrainingEnd <= p.TrainingStart || p.ThresholdAvailableAt < p.TrainingEnd || p.FrozenAt < p.ThresholdAvailableAt || p.Step <= 0 || p.FirstEnd <= p.Step || p.FrozenAt >= p.FirstEnd-p.Step || p.Cutoff < p.FrozenAt || p.Expected < 1 || p.Expected > ME271Max || int64(p.Expected-1) > (math.MaxInt64-p.FirstEnd)/p.Step || !me271Finite(p.PositiveThreshold) || !me271Finite(p.NegativeThreshold) || p.PositiveThreshold <= 0 || p.NegativeThreshold <= 0 {
		return ""
	}
	p.Cutoff = 0
	b, e := json.Marshal(p)
	if e != nil {
		return ""
	}
	h := sha256.Sum256(append([]byte("ME271-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}

// ME271Audit is a descriptive zero-reference semivariance contribution:
// sum of squared positive or negative log returns divided by the SAME valid
// observation count, including zeros. Not sample variance around a mean,
// annualized volatility, or forecast. Exact rational binary64 inputs avoid
// accumulation overflow and tiny-square underflow; threshold is inclusive
// caller-declared magnitude from a frozen training phase.
func ME271Audit(p ME271Plan, rows []ME271Observation) (ME271Report, error) {
	var z ME271Report
	bad := func() (ME271Report, error) { return z, fmt.Errorf("invalid ME271 synthetic profile") }
	sha := ME271PlanSHA(p)
	if sha == "" || len(rows) > 2*ME271Max {
		return bad()
	}
	last := p.FirstEnd + int64(p.Expected-1)*p.Step
	by := map[int64]ME271Observation{}
	for _, x := range rows {
		if x.AvailableAt > p.Cutoff || (!x.Known && x.AvailableAt == 0 && x.End > p.Cutoff) {
			continue
		}
		if x.Identity != p.Identity || x.PlanSHA != sha || x.End < p.FirstEnd || x.End > last || (x.End-p.FirstEnd)%p.Step != 0 || x.End > p.Cutoff {
			return bad()
		}
		if !x.Known {
			if x.AvailableAt != 0 || x.LogReturn != 0 {
				return bad()
			}
			// Explicit no-receipt sentinel is equivalent to omission, never a duplicate.
			continue
		}
		if _, ok := by[x.End]; ok {
			return bad()
		}
		if x.AvailableAt < x.End || !me271Finite(x.LogReturn) {
			return bad()
		}
		by[x.End] = x
	}
	r := ME271Report{Identity: p.Identity, PlanSHA: sha, Cutoff: p.Cutoff, TimeScale: p.Step, Expected: p.Expected, Status: "UNKNOWN_NO_VALID_OBSERVATIONS"}
	pos, neg := new(big.Rat), new(big.Rat)
	for i := 0; i < p.Expected; i++ {
		end := p.FirstEnd + int64(i)*p.Step
		if end > p.Cutoff {
			r.NotDue++
			continue
		}
		r.Due++
		x, ok := by[end]
		if !ok || !x.Known {
			r.Missing++
			continue
		}
		r.Known++
		v := x.LogReturn
		if v == 0 {
			r.Zero++
			continue
		}
		q := new(big.Rat).SetFloat64(v)
		square := new(big.Rat).Mul(q, q)
		if v > 0 {
			r.Positive++
			pos.Add(pos, square)
			if v >= p.PositiveThreshold {
				r.TailPositive++
			}
		} else {
			r.Negative++
			neg.Add(neg, square)
			if -v >= p.NegativeThreshold {
				r.TailNegative++
			}
		}
	}
	if r.Known == 0 {
		return r, nil
	}
	n := int64(r.Known)
	r.MetricsKnown = true
	r.PositiveSemivariance = new(big.Rat).Quo(pos, big.NewRat(n, 1)).RatString()
	r.NegativeSemivariance = new(big.Rat).Quo(neg, big.NewRat(n, 1)).RatString()
	r.PositiveTailFrequency = big.NewRat(int64(r.TailPositive), n).RatString()
	r.NegativeTailFrequency = big.NewRat(int64(r.TailNegative), n).RatString()
	r.PositiveCountFrequency = big.NewRat(int64(r.Positive), n).RatString()
	r.NegativeCountFrequency = big.NewRat(int64(r.Negative), n).RatString()
	r.Status = "PARTIAL_OBSERVED_ONLY_SYNTHETIC_PROFILE"
	if r.Missing == 0 && r.NotDue == 0 {
		r.FullProfileKnown = true
		r.Status = "COMPLETE_SYNTHETIC_PROFILE"
	}
	return r, nil
}
