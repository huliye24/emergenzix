package strategy

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
)

const c015MaxAssets = 4096
const c015MaxWindow = 4096

func c015Finite(x float64) bool  { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func c015Rat(x float64) *big.Rat { return new(big.Rat).SetFloat64(x) }
func c015Float(x *big.Rat) (float64, bool) {
	v, _ := x.Float64()
	if !c015Finite(v) || (v == 0 && x.Sign() != 0) {
		return 0, false
	}
	return v, true
}
func c015Token(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}

// ReversalRule is the legacy single-series SMA/RSI control ONLY.
// It is not the cross-sectional reversal model.
type T900x328ReversalRule struct {
	ShortWindow, LongWindow int
	RsiThreshold            float64
}

func T900x328NewReversalRule(rsiThreshold float64) *T900x328ReversalRule {
	return &T900x328ReversalRule{3, 10, rsiThreshold}
}
func (r *T900x328ReversalRule) Validate() error {
	if r == nil || r.ShortWindow < 1 || r.LongWindow <= r.ShortWindow || r.LongWindow > c015MaxWindow || !c015Finite(r.RsiThreshold) || r.RsiThreshold <= 0 || r.RsiThreshold >= 100 {
		return fmt.Errorf("invalid legacy reversal config")
	}
	return nil
}
func (r *T900x328ReversalRule) ShouldReverse(prices []float64, lastRsi float64) bool {
	if r.Validate() != nil || len(prices) <= r.LongWindow || len(prices) > c015MaxWindow+1 || !c015Finite(lastRsi) || lastRsi < 0 || lastRsi > 100 {
		return false
	}
	for _, v := range prices {
		if !c015Finite(v) || v <= 0 {
			return false
		}
	}
	mean := func(a []float64) *big.Rat {
		var s big.Rat
		for _, v := range a {
			s.Add(&s, c015Rat(v))
		}
		return s.Quo(&s, big.NewRat(int64(len(a)), 1))
	}
	n := len(prices)
	sp, lp := mean(prices[n-r.ShortWindow-1:n-1]), mean(prices[n-r.LongWindow-1:n-1])
	sc, lc := mean(prices[n-r.ShortWindow:]), mean(prices[n-r.LongWindow:])
	return sp.Cmp(lp) <= 0 && sc.Cmp(lc) > 0 && lastRsi < r.RsiThreshold
}

type C015Identity struct{ Scope, Dataset, Version, Source, Venue, QuoteUnit, TimeUnit, RSIRecipe string }
type C015Plan struct {
	Identity C015Identity
	Universe []string
	// A complete frozen point-in-time cross-section with a fixed rank window,
	// evaluation cutoff, and subsequent horizon separate from the rank.
	FrozenAt, RankStart, RankEnd, DecisionAt, OutcomeEnd, Cutoff int64
	TailCount                                                    int
	RSILower, RSIUpper                                           float64
}
type C015Feature struct {
	Identity                                             C015Identity
	Asset                                                string
	From, To, StartAvailable, EndAvailable, RSIAvailable int64
	StartClose, EndClose, RSI                            float64
	PriceKnown, RSIKnown                                 bool
}
type C015Outcome struct {
	Identity              C015Identity
	Asset                 string
	From, To, AvailableAt int64
	EndClose              float64
	Known                 bool
}
type C015Rank struct {
	Asset, RankReturnExact, RankZone, RSIZone string
	Rank                                      int
	RankReturn, RSI, ForwardReturn            float64
	OutcomeKnown, RSIKnown                    bool
}
type C015Group struct {
	Count             int
	MeanForwardReturn float64
	MeanKnown         bool
}
type C015Report struct {
	Expected, KnownRankInputs, MissingRankInputs, KnownRSI, MissingRSI, RawKnownOutcomes, KnownOutcomes, MissingOutcomes int
	Ranks                                                                                                                []C015Rank
	RankLow, RankHigh, RankMid, RSILow, RSIHigh, RSIMid                                                                  C015Group
	Status, Execution, Costs, Empirical                                                                                  string
}

func C015Audit(p C015Plan, in []C015Feature, outcomes []C015Outcome) (C015Report, error) {
	bad := C015Report{Status: "INVALID", Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
	z := p.Identity
	n := len(p.Universe)
	if z.Scope != "SYNTHETIC_ONLY" || !c015Token(z.Dataset) || !c015Token(z.Version) || !c015Token(z.Source) || !c015Token(z.Venue) || !c015Token(z.QuoteUnit) || !c015Token(z.RSIRecipe) || z.TimeUnit != "UTC-ms" ||
		n < 2 || n > c015MaxAssets || p.TailCount < 1 || p.TailCount > n/2 || len(in) > n || len(outcomes) > n || p.FrozenAt < 0 || p.RankStart < p.FrozenAt || p.RankEnd <= p.RankStart || p.DecisionAt < p.RankEnd || p.OutcomeEnd <= p.DecisionAt || p.Cutoff < p.OutcomeEnd ||
		!c015Finite(p.RSILower) || !c015Finite(p.RSIUpper) || p.RSILower < 0 || p.RSIUpper > 100 || p.RSILower >= p.RSIUpper {
		return bad, errors.New("invalid frozen C015 plan")
	}
	members := make(map[string]bool, n)
	for _, a := range p.Universe {
		if !c015Token(a) || members[a] {
			return bad, errors.New("duplicate/invalid C015 asset")
		}
		members[a] = true
	}
	feat := make(map[string]C015Feature, n)
	future := make(map[string]C015Outcome, n)
	r := C015Report{Expected: n, Status: "UNKNOWN", Execution: "NOT_EVALUATED", Costs: "NOT_EVALUATED", Empirical: "HOLD"}
	for _, v := range in {
		_, seen := feat[v.Asset]
		if !c015Token(v.Asset) || !members[v.Asset] || seen || v.Identity != z || v.From != p.RankStart || v.To != p.RankEnd {
			return bad, errors.New("duplicate/foreign C015 feature")
		}
		if v.PriceKnown {
			if !c015Finite(v.StartClose) || !c015Finite(v.EndClose) || v.StartClose <= 0 || v.EndClose <= 0 || v.StartAvailable < v.From || v.EndAvailable < v.To || v.StartAvailable > v.EndAvailable || v.EndAvailable > p.DecisionAt {
				return bad, errors.New("invalid/future C015 prices")
			}
			r.KnownRankInputs++
		} else if v.StartAvailable != 0 || v.EndAvailable != 0 || v.StartClose != 0 || v.EndClose != 0 {
			return bad, errors.New("unknown C015 price payload")
		}
		if v.RSIKnown {
			if !c015Finite(v.RSI) || v.RSI < 0 || v.RSI > 100 || v.RSIAvailable < p.RankEnd || v.RSIAvailable > p.DecisionAt {
				return bad, errors.New("invalid/future C015 RSI")
			}
			r.KnownRSI++
		} else if v.RSIAvailable != 0 || v.RSI != 0 {
			return bad, errors.New("unknown C015 RSI payload")
		}
		feat[v.Asset] = v
	}
	for _, v := range outcomes {
		_, seen := future[v.Asset]
		if !c015Token(v.Asset) || !members[v.Asset] || seen || v.Identity != z || v.From != p.RankEnd || v.To != p.OutcomeEnd {
			return bad, errors.New("duplicate/foreign C015 outcome")
		}
		if v.Known {
			if !c015Finite(v.EndClose) || v.EndClose <= 0 || v.AvailableAt < v.To || v.AvailableAt > p.Cutoff {
				return bad, errors.New("invalid/future C015 outcome")
			}
		} else if v.AvailableAt != 0 || v.EndClose != 0 {
			return bad, errors.New("unknown C015 outcome payload")
		}
		future[v.Asset] = v
	}
	r.MissingRankInputs = n - r.KnownRankInputs
	r.MissingRSI = n - r.KnownRSI
	for _, a := range p.Universe {
		if f := feat[a]; f.PriceKnown && future[a].Known {
			r.RawKnownOutcomes++
			q := new(big.Rat).Quo(new(big.Rat).Sub(c015Rat(future[a].EndClose), c015Rat(f.EndClose)), c015Rat(f.EndClose))
			if _, ok := c015Float(q); ok {
				r.KnownOutcomes++
			}
		}
	}
	r.MissingOutcomes = n - r.KnownOutcomes
	// Never rank only the surviving assets from a predeclared universe.
	if r.MissingRankInputs != 0 {
		return r, nil
	}
	type exact struct {
		rank C015Rank
		ret  *big.Rat
	}
	ordered := make([]exact, 0, n)
	for _, a := range p.Universe {
		f := feat[a]
		ret := new(big.Rat).Quo(new(big.Rat).Sub(c015Rat(f.EndClose), c015Rat(f.StartClose)), c015Rat(f.StartClose))
		v, ok := c015Float(ret)
		if !ok {
			return r, nil
		}
		x := C015Rank{Asset: a, RankReturnExact: ret.RatString(), RankReturn: v, RankZone: "UNKNOWN", RSIZone: "UNKNOWN", RSIKnown: f.RSIKnown, RSI: f.RSI}
		if f.RSIKnown {
			x.RSIZone = "MID"
			if f.RSI <= p.RSILower {
				x.RSIZone = "LOW"
			} else if f.RSI >= p.RSIUpper {
				x.RSIZone = "HIGH"
			}
		}
		if o := future[a]; o.Known {
			x.ForwardReturn, x.OutcomeKnown = c015Float(new(big.Rat).Quo(new(big.Rat).Sub(c015Rat(o.EndClose), c015Rat(f.EndClose)), c015Rat(f.EndClose)))
		}
		ordered = append(ordered, exact{x, ret})
	}
	sort.Slice(ordered, func(i, j int) bool {
		c := ordered[i].ret.Cmp(ordered[j].ret)
		if c == 0 {
			return ordered[i].rank.Asset < ordered[j].rank.Asset
		}
		return c < 0
	})
	tiesAtBoundary := ordered[p.TailCount-1].ret.Cmp(ordered[p.TailCount].ret) == 0 || ordered[n-p.TailCount-1].ret.Cmp(ordered[n-p.TailCount].ret) == 0
	for i := range ordered {
		x := &ordered[i].rank
		if i > 0 && ordered[i].ret.Cmp(ordered[i-1].ret) == 0 {
			x.Rank = ordered[i-1].rank.Rank
		} else {
			x.Rank = i + 1
		}
		if !tiesAtBoundary {
			x.RankZone = "MID"
			if i < p.TailCount {
				x.RankZone = "LOW"
			} else if i >= n-p.TailCount {
				x.RankZone = "HIGH"
			}
		}
		r.Ranks = append(r.Ranks, *x)
	}
	// Outcomes are descriptive mark returns, not executable P&L. Do not
	// silently select future survivors when reporting group comparisons.
	if tiesAtBoundary || r.MissingRSI != 0 || r.MissingOutcomes != 0 {
		return r, nil
	}
	for _, x := range r.Ranks {
		if !x.OutcomeKnown {
			return r, nil
		}
	}
	var sums [6]big.Rat
	groups := []*C015Group{&r.RankLow, &r.RankHigh, &r.RankMid, &r.RSILow, &r.RSIHigh, &r.RSIMid}
	for _, x := range r.Ranks {
		for k, zone := range []string{x.RankZone, x.RSIZone} {
			j := 2
			if zone == "LOW" {
				j = 0
			} else if zone == "HIGH" {
				j = 1
			}
			j += 3 * k
			groups[j].Count++
			sums[j].Add(&sums[j], c015Rat(x.ForwardReturn))
		}
	}
	for i, g := range groups {
		if g.Count > 0 {
			g.MeanForwardReturn, g.MeanKnown = c015Float(new(big.Rat).Quo(&sums[i], big.NewRat(int64(g.Count), 1)))
		}
	}
	r.Status = "SYNTHETIC_COMPARISON_ONLY"
	return r, nil
}
