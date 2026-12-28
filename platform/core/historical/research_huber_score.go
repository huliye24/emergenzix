package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"unicode/utf8"
)

const ResearchHuberMax = 4096

type ResearchHuberPlan struct {
	Scope, FixtureID, ResidualUnit string
	Delta                          float64
	Expected                       int
}
type ResearchHuberPair struct {
	PlanSHA             string
	Index               int
	Known               bool
	Observed, Predicted float64
}
type ResearchHuberReport struct {
	PlanSHA, ResidualUnit, LossUnit, Status, ExactSum, ExactMean           string
	Expected, Received, Known, Missing, ExplicitUnknown, Quadratic, Linear int
	MeanKnown, Complete, ActualVerified                                    bool
	Sum, Mean                                                              float64
}

func huberFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func ResearchHuberPlanSHA(p ResearchHuberPlan) string {
	if p.Scope != "SYNTHETIC_ONLY" || len(p.FixtureID) < 1 || len(p.FixtureID) > 128 || !utf8.ValidString(p.FixtureID) || len(p.ResidualUnit) < 1 || len(p.ResidualUnit) > 64 || !utf8.ValidString(p.ResidualUnit) || !huberFinite(p.Delta) || p.Delta <= 0 || p.Expected < 1 || p.Expected > ResearchHuberMax {
		return ""
	}
	b, _ := json.Marshal(p)
	d := sha256.Sum256(append([]byte("huber-fixed-v1\x00"), b...))
	return hex.EncodeToString(d[:])
}

// Exact dyadic binary64 inputs, residual=prediction-observation. Huber loss
// is r^2/2 up to delta, delta*(|r|-delta/2) thereafter; loss has squared
// residual units. Exact rationals preserve continuity and prevent intermediate
// overflow. Float views are rounded once; nonzero underflow or overflow reject.
func ResearchHuberScore(p ResearchHuberPlan, pairs []ResearchHuberPair) (ResearchHuberReport, error) {
	bad := func() (ResearchHuberReport, error) {
		return ResearchHuberReport{}, fmt.Errorf("invalid or unrepresentable synthetic Huber score")
	}
	h := ResearchHuberPlanSHA(p)
	if h == "" || len(pairs) > ResearchHuberMax {
		return bad()
	}
	out := ResearchHuberReport{PlanSHA: h, ResidualUnit: p.ResidualUnit, LossUnit: "(" + p.ResidualUnit + ")^2", Status: "UNKNOWN_NO_VALID_PAIRS", Expected: p.Expected, Received: len(pairs)}
	sum := new(big.Rat)
	k := new(big.Rat).SetFloat64(p.Delta)
	two := big.NewRat(2, 1)
	seen := map[int]bool{}
	for _, x := range pairs {
		if x.PlanSHA != h || x.Index < 0 || x.Index >= p.Expected || seen[x.Index] || !huberFinite(x.Observed) || !huberFinite(x.Predicted) {
			return bad()
		}
		seen[x.Index] = true
		if !x.Known {
			if x.Observed != 0 || x.Predicted != 0 {
				return bad()
			}
			out.ExplicitUnknown++
			continue
		}
		out.Known++
		r := new(big.Rat).Sub(new(big.Rat).SetFloat64(x.Predicted), new(big.Rat).SetFloat64(x.Observed))
		r.Abs(r)
		loss := new(big.Rat)
		if r.Cmp(k) <= 0 {
			out.Quadratic++
			loss.Quo(loss.Mul(r, r), two)
		} else {
			out.Linear++
			loss.Mul(k, loss.Sub(r, new(big.Rat).Quo(k, two)))
		}
		sum.Add(sum, loss)
	}
	out.Missing = out.Expected - out.Received
	if out.Known == 0 {
		return out, nil
	}
	mean := new(big.Rat).Quo(sum, big.NewRat(int64(out.Known), 1))
	out.Sum, _ = sum.Float64()
	out.Mean, _ = mean.Float64()
	if !huberFinite(out.Sum) || !huberFinite(out.Mean) || (sum.Sign() != 0 && out.Sum == 0) || (mean.Sign() != 0 && out.Mean == 0) {
		return bad()
	}
	out.ExactSum = sum.RatString()
	out.ExactMean = mean.RatString()
	out.MeanKnown = true
	out.Complete = out.Known == out.Expected
	out.Status = "SYNTHETIC_VALID_PAIRS_ONLY"
	if out.Complete {
		out.Status = "SYNTHETIC_COMPLETE"
	}
	return out, nil
}
