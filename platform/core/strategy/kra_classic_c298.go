package strategy

import (
	"fmt"
	"math"
	"math/big"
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
	return c298Cost(o).Cmp(c298Scaled(c298MaxBP)) <= 0
}

// Every bounded finite binary64 input is an exact dyadic integer when
// multiplied by 2^1074. Do arithmetic and loss classification on that common
// scale, avoiding premature rounding from sequential floating subtraction.
// The scale is implicit; at most ~1100 bits per input and ~2240 bits for
// bounded centered products, irrespective of caller-supplied numeric scale.
func c298Scaled(v float64) *big.Int {
	bits := math.Float64bits(v)
	exp := (bits >> 52) & 0x7ff
	mant := bits & ((uint64(1) << 52) - 1)
	if exp != 0 {
		mant |= uint64(1) << 52
	}
	z := new(big.Int).SetUint64(mant)
	if exp > 0 {
		z.Lsh(z, uint(exp-1))
	}
	if bits>>63 != 0 {
		z.Neg(z)
	}
	return z
}
func c298Cost(o C298Return) *big.Int {
	z := c298Scaled(o.FeeBP)
	z.Add(z, c298Scaled(o.SlippageBP))
	return z.Add(z, c298Scaled(o.FundingBP))
}
func c298Net(o C298Return) *big.Int {
	z := c298Scaled(o.GrossBP)
	return z.Sub(z, c298Cost(o))
}
func c298Float(z *big.Int) float64 {
	f := new(big.Float).SetInt(z)
	f.SetMantExp(f, -1074)
	out, _ := f.Float64()
	return out
}

type c298Moments struct {
	n                     int
	sx, sy, sxx, syy, sxy big.Int
}

func (s *c298Moments) add(x, y *big.Int) {
	s.n++
	s.sx.Add(&s.sx, x)
	s.sy.Add(&s.sy, y)
	var p big.Int
	p.Mul(x, x)
	s.sxx.Add(&s.sxx, &p)
	p.Mul(y, y)
	s.syy.Add(&s.syy, &p)
	p.Mul(x, y)
	s.sxy.Add(&s.sxy, &p)
}
func (s *c298Moments) result(min int, threshold float64) (float64, bool, bool) {
	if s.n < min {
		return 0, false, false
	}
	n := big.NewInt(int64(s.n))
	var vx, vy, cov, tmp big.Int
	vx.Mul(&s.sxx, n)
	tmp.Mul(&s.sx, &s.sx)
	vx.Sub(&vx, &tmp)
	vy.Mul(&s.syy, n)
	tmp.Mul(&s.sy, &s.sy)
	vy.Sub(&vy, &tmp)
	if vx.Sign() <= 0 || vy.Sign() <= 0 {
		return 0, false, false
	}
	cov.Mul(&s.sxy, n)
	tmp.Mul(&s.sx, &s.sy)
	cov.Sub(&cov, &tmp)
	var sq, den big.Int
	sq.Mul(&cov, &cov)
	den.Mul(&vx, &vy)
	cmp := sq.Cmp(&den)
	if cmp > 0 {
		return 0, false, false
	}
	// Compare positive correlation >= exact supplied binary64 threshold by
	// squaring both sides and cross-multiplying integers; avoid sqrt/roundoff
	// near any threshold, especially the mathematically perfect +1 endpoint.
	tr := new(big.Rat).SetFloat64(threshold)
	var lhs, rhs big.Int
	lhs.Mul(tr.Denom(), tr.Denom())
	lhs.Mul(&lhs, &sq)
	rhs.Mul(tr.Num(), tr.Num())
	rhs.Mul(&rhs, &den)
	high := cov.Sign() > 0 && lhs.Cmp(&rhs) >= 0
	if cmp == 0 {
		if cov.Sign() > 0 {
			return 1, true, high
		}
		return -1, true, high
	}
	if cov.Sign() == 0 {
		return 0, true, false
	}
	// Display is rounded only after the exact classification. Reserve +/-1
	// for true endpoints, so near-perfect values never display as certified 1.
	f := new(big.Float).SetPrec(128).SetInt(&cov)
	root := new(big.Float).SetPrec(128).SetInt(&den)
	root.Sqrt(root)
	f.Quo(f, root)
	v, _ := f.Float64()
	if !c298Finite(v) {
		return 0, false, false
	}
	if math.Abs(v) >= 1 {
		v = math.Copysign(math.Nextafter(1, 0), v)
	}
	return v, true, high
}

// C298SynchronousStress compares caller-frozen aligned intervals. Each
// account series uses the same explicit grid, not index alignment inferred
// from independent histories. This is a synthetic equal-unit-notional stress
// diagnostic, not verified returns or proof of independence. Pair correlations
// use pairwise valid observations and list their own denominators. The
// aggregate uses fully known intervals only; missing intervals are UNKNOWN,
// never reported as flat or zero profit. Net, costs, loss signs, cumulative
// drawdown, and threshold comparisons are exact on finite binary64 inputs;
// displayed metrics are rounded only at output. No account access.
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
	var aggregate, aggregateCost, tail, drawdown, peak big.Int
	for i := range intervals {
		var sum, cost big.Int
		losses, active := 0, 0
		known := true
		for _, a := range sorted {
			o := a.Returns[i]
			if !o.Known {
				known = false
				break
			}
			v := c298Net(o)
			sum.Add(&sum, v)
			cost.Add(&cost, c298Cost(o))
			if v.Sign() < 0 {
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
		aggregate.Add(&aggregate, &sum)
		aggregateCost.Add(&aggregateCost, &cost)
		if losses == m {
			out.AllAccountsLossIntervals++
		}
		if losses > 0 {
			out.AnyAccountLossIntervals++
		}
		if active == 0 {
			out.FlatIntervals++
		}
		if out.CompleteIntervals == 1 || sum.Cmp(&tail) < 0 {
			tail.Set(&sum)
		}
		if aggregate.Cmp(&peak) > 0 {
			peak.Set(&aggregate)
		}
		var dd big.Int
		dd.Sub(&peak, &aggregate)
		if dd.Cmp(&drawdown) > 0 {
			drawdown.Set(&dd)
		}
	}
	out.AggregateNetBP = c298Float(&aggregate)
	out.AggregateCostBP = c298Float(&aggregateCost)
	out.AggregateLeftTailBP = c298Float(&tail)
	out.AggregateMaxDrawdownBP = c298Float(&drawdown)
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
				if u.Sign() < 0 && v.Sign() < 0 {
					q.JointLosses++
				}
			}
			q.Valid = s.n
			q.Unknown = n - q.Valid
			q.Correlation, q.CorrelationKnown, q.HighCorrelation = s.result(cfg.MinPairSamples, cfg.HighCorrelationThreshold)
			out.Pairs = append(out.Pairs, q)
		}
	}
	return out, nil
}
