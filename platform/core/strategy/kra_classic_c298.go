package strategy

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

const c298MaxRows = 100000
const c298MaxAccounts = 64
const c298MaxWork = 2000000
const c298MaxBP = 1000000.0

// C298Return is a fixed unit-notional interval result in basis points.
// Known=false requires zero payload; no imputation. Active=false means known
// flat and requires zero return/cost. Costs are separately specified positive
// adverse charges, not funding estimates or an execution promise.
type C298Return struct {
	Known, Active                         bool
	GrossBP, FeeBP, SlippageBP, FundingBP float64
	AvailableAt                           int64
}
type C298Account struct {
	ID      string
	Returns []C298Return
}
type C298Interval struct{ Start, End int64 }
type C298Config struct {
	DatasetVersion, Partition string
	Cutoff                    int64
	MinPairSamples            int
	HighCorrelationThreshold  float64
}
type C298Pair struct {
	A, B                                  string
	Expected, Valid, Unknown, JointLosses int
	Correlation                           float64
	CorrelationKnown, HighCorrelation     bool
}
type C298Report struct {
	DatasetVersion, Partition                                                      string
	Cutoff                                                                         int64
	ExpectedIntervals, CompleteIntervals, UnknownIntervals                         int
	AccountCount, AllAccountsLossIntervals, AnyAccountLossIntervals, FlatIntervals int
	AggregateNetBP, AggregateLeftTailBP, AggregateMaxDrawdownBP, AggregateCostBP   float64
	AggregateKnown                                                                 bool
	// Never assert the accounts or time intervals are independent samples.
	IndependentSamplesClaimed bool
	Scope                     string
	Pairs                     []C298Pair
}

func c298ID(s string) bool      { return s != "" && len(s) <= 128 && strings.TrimSpace(s) == s }
func c298Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func c298ReturnValid(o C298Return, w C298Interval, cutoff int64) bool {
	if !o.Known {
		return o == (C298Return{})
	}
	if o.AvailableAt < w.End || o.AvailableAt > cutoff {
		return false
	}
	if !o.Active {
		return o.GrossBP == 0 && o.FeeBP == 0 && o.SlippageBP == 0 && o.FundingBP == 0
	}
	if !c298Finite(o.GrossBP) || o.GrossBP < -10000 || o.GrossBP > c298MaxBP {
		return false
	}
	for _, v := range []float64{o.FeeBP, o.SlippageBP, o.FundingBP} {
		if !c298Finite(v) || v < 0 || v > c298MaxBP {
			return false
		}
	}
	return o.FeeBP+o.SlippageBP+o.FundingBP <= c298MaxBP
}
func c298Net(o C298Return) float64  { return o.GrossBP - o.FeeBP - o.SlippageBP - o.FundingBP }
func c298Cost(o C298Return) float64 { return o.FeeBP + o.SlippageBP + o.FundingBP }

type c298Moments struct {
	n                   int
	mx, my, vx, vy, cov float64
}

func (s *c298Moments) add(x, y float64) {
	s.n++
	dx, dy := x-s.mx, y-s.my
	s.mx += dx / float64(s.n)
	s.my += dy / float64(s.n)
	s.vx += dx * (x - s.mx)
	s.vy += dy * (y - s.my)
	s.cov += dx * (y - s.my)
}
func (s c298Moments) result(min int) (float64, bool) {
	if s.n < min || s.vx <= 0 || s.vy <= 0 {
		return 0, false
	}
	v := s.cov / math.Sqrt(s.vx) / math.Sqrt(s.vy)
	if !c298Finite(v) || math.Abs(v) > 1+1e-12 {
		return 0, false
	}
	return math.Max(-1, math.Min(1, v)), true
}

// C298SynchronousStress compares caller-frozen aligned intervals. Each
// account series uses the same explicit grid, not index alignment inferred
// from independent histories. This is a synthetic equal-unit-notional stress
// diagnostic, not verified returns or proof of independence. Pair correlations
// use pairwise valid observations and list their own denominators. The
// aggregate uses fully known intervals only; missing intervals are UNKNOWN,
// never reported as flat or zero profit. No fitted parameters or account access.
func C298SynchronousStress(cfg C298Config, intervals []C298Interval, accounts []C298Account) (C298Report, error) {
	fail := func() (C298Report, error) { return C298Report{}, fmt.Errorf("invalid C298 frozen synchronous stress") }
	n, m := len(intervals), len(accounts)
	if !c298ID(cfg.DatasetVersion) || (cfg.Partition != "SYNTHETIC" && cfg.Partition != "OFFLINE_DEVELOPMENT") || cfg.Cutoff <= 0 || n < 3 || n > c298MaxRows || m < 2 || m > c298MaxAccounts || cfg.MinPairSamples < 3 || cfg.MinPairSamples > n || !c298Finite(cfg.HighCorrelationThreshold) || cfg.HighCorrelationThreshold <= 0 || cfg.HighCorrelationThreshold > 1 {
		return fail()
	}
	if n > c298MaxWork/(m*(m-1)/2+m) {
		return fail()
	}
	var last int64
	for _, w := range intervals {
		if w.Start < 0 || w.Start < last || w.End <= w.Start || w.End > cfg.Cutoff {
			return fail()
		}
		last = w.End
	}
	sorted := append([]C298Account(nil), accounts...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
	for i, a := range sorted {
		if !c298ID(a.ID) || (i > 0 && sorted[i-1].ID == a.ID) || len(a.Returns) != n {
			return fail()
		}
		for j, o := range a.Returns {
			if !c298ReturnValid(o, intervals[j], cfg.Cutoff) {
				return fail()
			}
		}
	}
	out := C298Report{DatasetVersion: cfg.DatasetVersion, Partition: cfg.Partition, Cutoff: cfg.Cutoff, ExpectedIntervals: n, AccountCount: m, Scope: "SYNTHETIC_ALIGNED_EQUAL_NOTIONAL_STRESS_NOT_INDEPENDENT_SAMPLES"}
	var peak float64
	for i := range intervals {
		sum, cost := 0.0, 0.0
		losses, active := 0, 0
		known := true
		for _, a := range sorted {
			o := a.Returns[i]
			if !o.Known {
				known = false
				break
			}
			v := c298Net(o)
			sum += v
			cost += c298Cost(o)
			if v < 0 {
				losses++
			}
			if o.Active {
				active++
			}
		}
		if !known {
			continue
		}
		out.CompleteIntervals++
		out.AggregateNetBP += sum
		out.AggregateCostBP += cost
		if losses == m {
			out.AllAccountsLossIntervals++
		}
		if losses > 0 {
			out.AnyAccountLossIntervals++
		}
		if active == 0 {
			out.FlatIntervals++
		}
		if out.CompleteIntervals == 1 || sum < out.AggregateLeftTailBP {
			out.AggregateLeftTailBP = sum
		}
		if out.AggregateNetBP > peak {
			peak = out.AggregateNetBP
		}
		if dd := peak - out.AggregateNetBP; dd > out.AggregateMaxDrawdownBP {
			out.AggregateMaxDrawdownBP = dd
		}
	}
	out.UnknownIntervals = n - out.CompleteIntervals
	out.AggregateKnown = out.CompleteIntervals > 0
	for i, a := range sorted {
		for _, b := range sorted[i+1:] {
			q := C298Pair{A: a.ID, B: b.ID, Expected: n}
			var s c298Moments
			for j, x := range a.Returns {
				y := b.Returns[j]
				if !x.Known || !y.Known {
					continue
				}
				u, v := c298Net(x), c298Net(y)
				s.add(u, v)
				if u < 0 && v < 0 {
					q.JointLosses++
				}
			}
			q.Valid = s.n
			q.Unknown = n - q.Valid
			q.Correlation, q.CorrelationKnown = s.result(cfg.MinPairSamples)
			q.HighCorrelation = q.CorrelationKnown && q.Correlation >= cfg.HighCorrelationThreshold
			out.Pairs = append(out.Pairs, q)
		}
	}
	return out, nil
}
