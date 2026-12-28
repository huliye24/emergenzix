package strategy

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// C037 bounds the diagnostic, not trading or model-selection parameters.
// This is a self-contained research hypothesis, not a reproduction of a named
// strategy or a verified empirical result. Source/registry and E0 holdout
// verification remain external prerequisites.
const (
	maxC037Rows      = 100000
	maxC037Lag       = 32
	maxC037Work      = 2000000
	maxC037ReturnBP  = 1000000
	c037TieTolerance = 1e-12
)

// C037Observation is a frozen simple interval return, in basis points, on
// [Start, End]. Timestamps are caller-supplied UTC Unix milliseconds. The
// return is unknown to any predictor before AvailableAt (>= End).
// Missing observations must be explicit (Known=false, zero payload).
type C037Observation struct {
	Start, End  int64
	AvailableAt int64
	ReturnBP    float64
	Known       bool
}

// C037Config freezes metadata, lag candidates, comparison and execution costs.
// Partition must be SYNTHETIC or OFFLINE_DEVELOPMENT; no sealed input is read.
// FundingBP is a fixed adverse per-turn funding charge, not a measured funding
// rate. All costs are BP per complete, hypothetical unit-notional period.
// The supplied lag list is not optimized on this sample.
type C037Config struct {
	DatasetVersion, MarketX, MarketY, Partition string
	Cutoff                                      int64
	Lags                                        []int
	MinCommonSamples                            int
	FeeBP, SlippageBP, FundingBP                float64
}

// C037Economics reports additive unit-notional BP diagnostics, not a portfolio
// or tradable return. Unknown anchors are excluded, zero signs are flat,
// costs apply to each nonzero diagnostic position independently, and no
// compounding, leverage, capital, market data fetch, or order logic is used.
// LeftTailBP is the empirical minimum (including zero/flat rows).
type C037Economics struct {
	Valid, Expected, Unknown                                      int
	Positions, Longs, Shorts, Flat, Losses                        int
	MeanNetBP, TotalNetBP, MaxDrawdownBP, LeftTailBP, TotalCostBP float64
	Known                                                         bool
}

type C037LagDiagnostic struct {
	// Negative: X predicts a later Y interval. Positive: Y predicts a later
	// X interval. Zero: simultaneous descriptive association ONLY.
	Lag              int
	Correlation      float64
	CorrelationKnown bool
	// Opportunity counts are per-lag, before applying other lags' mask,
	// within the report's fixed shared horizon. The natural extra tail
	// (shorter lags only) is counted explicitly, not silently treated as
	// observed or missing. IndependentEligible+IndependentMissing+
	// IndependentLate equals report.ExpectedAnchors.
	IndependentEligible, IndependentMissing, IndependentLate int
	CrossLagExcludedEligible, TailOutsideSharedHorizon       int
	// Shared-mask, conditional complete-case economics. Selection may
	// depend on later outcomes of another lag: NOT realized or tradeable
	// performance. Do not interpret a favorable conditional number as
	// a favorable independent eligible-pair diagnostic.
	SignFollowing, AlwaysLong, AlwaysFlat C037Economics
	// Own eligible-pair, observed-only economics on the same preregistered
	// horizon, WITHOUT excluding rows for other lags. Explicit unknown
	// pairs still preclude interpreting this as full realized performance.
	IndependentSignFollowing, IndependentAlwaysLong, IndependentAlwaysFlat C037Economics
}

type C037Report struct {
	DatasetVersion, MarketX, MarketY, Partition      string
	Cutoff                                           int64
	ExpectedAnchors, CommonAnchors, MinCommonSamples int
	FirstStart, LastEnd, StepMillis                  int64
	ExcludedMissing, ExcludedLate                    int
	FeeBP, SlippageBP, FundingBP                     float64
	// All candidate correlations remain visible; tied/undefined results
	// never nominate an arbitrary winner. BestKnown is descriptive only.
	EconomicsScope  string
	BestKnown       bool
	BestLag         int
	BestCorrelation float64
	Reason          string
	Lags            []C037LagDiagnostic
}

func c037Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

func c037Validate(cfg C037Config, x, y []C037Observation) ([]int, int, error) {
	if strings.TrimSpace(cfg.DatasetVersion) == "" || strings.TrimSpace(cfg.MarketX) == "" || strings.TrimSpace(cfg.MarketY) == "" || cfg.MarketX == cfg.MarketY || (cfg.Partition != "SYNTHETIC" && cfg.Partition != "OFFLINE_DEVELOPMENT") || cfg.Cutoff <= 0 {
		return nil, 0, fmt.Errorf("invalid frozen market/data metadata or partition")
	}
	if len(x) != len(y) || len(x) < 4 || len(x) > maxC037Rows || len(cfg.Lags) == 0 || len(cfg.Lags) > 2*maxC037Lag+1 || cfg.MinCommonSamples < 4 || cfg.MinCommonSamples > len(x) {
		return nil, 0, fmt.Errorf("invalid sample, lag or minimum-overlap count")
	}
	if len(x) > maxC037Work/len(cfg.Lags) {
		return nil, 0, fmt.Errorf("lag work budget exceeded")
	}
	for _, c := range []float64{cfg.FeeBP, cfg.SlippageBP, cfg.FundingBP} {
		if !c037Finite(c) || c < 0 || c > maxC037ReturnBP {
			return nil, 0, fmt.Errorf("invalid nonnegative BP cost")
		}
	}
	if cfg.FeeBP+cfg.SlippageBP+cfg.FundingBP > maxC037ReturnBP {
		return nil, 0, fmt.Errorf("combined cost exceeds BP bound")
	}
	lags := append([]int(nil), cfg.Lags...)
	sort.Ints(lags)
	maxAbs := 0
	for i, k := range lags {
		if k < -maxC037Lag || k > maxC037Lag || (i > 0 && k == lags[i-1]) {
			return nil, 0, fmt.Errorf("invalid or duplicate candidate lag")
		}
		a := k
		if a < 0 {
			a = -a
		}
		if a > maxAbs {
			maxAbs = a
		}
	}
	// Explicit identical, regularly sampled interval grid; no matching
	// by nearest timestamp, forward filling or implicit as-of guesses.
	if x[0].Start < 0 || x[0].End <= x[0].Start {
		return nil, 0, fmt.Errorf("invalid first interval")
	}
	step := x[0].End - x[0].Start
	for i := range x {
		a, b := x[i], y[i]
		if a.Start < 0 || a.End <= a.Start || a.End > cfg.Cutoff || a.End-a.Start != step || b.Start != a.Start || b.End != a.End || (i > 0 && a.Start != x[i-1].End) {
			return nil, 0, fmt.Errorf("grid mismatch, gap or cutoff at row %d", i)
		}
		for _, p := range []C037Observation{a, b} {
			if !p.Known {
				if p.AvailableAt != 0 || p.ReturnBP != 0 {
					return nil, 0, fmt.Errorf("missing row carries a value at %d", i)
				}
				continue
			}
			if p.AvailableAt < p.End || p.AvailableAt > cfg.Cutoff || !c037Finite(p.ReturnBP) || p.ReturnBP < -10000 || p.ReturnBP > maxC037ReturnBP {
				return nil, 0, fmt.Errorf("invalid availability or bounded simple BP return at %d", i)
			}
		}
	}
	return lags, maxAbs, nil
}

// For either nonzero direction, predictor interval finishes before or at
// the target interval's start. Availability must be <= target start, not
// target close, to avoid using partially realized target returns.
func c037Pair(x, y []C037Observation, i, lag int) (C037Observation, C037Observation) {
	if lag < 0 {
		return x[i], y[i-lag]
	}
	if lag > 0 {
		return y[i], x[i+lag]
	}
	return x[i], y[i]
}

type c037Corr struct {
	n                             int
	meanX, meanY, varX, varY, cov float64
}

func (s *c037Corr) add(x, y float64) {
	s.n++
	dx := x - s.meanX
	dy := y - s.meanY
	s.meanX += dx / float64(s.n)
	s.meanY += dy / float64(s.n)
	s.varX += dx * (x - s.meanX)
	s.varY += dy * (y - s.meanY)
	s.cov += dx * (y - s.meanY)
}
func (s c037Corr) result() (float64, bool) {
	if s.n < 4 || !(s.varX > 0 && s.varY > 0) {
		return 0, false
	}
	// Bounded BP and rows keep every accumulator in range.
	r := (s.cov / math.Sqrt(s.varX)) / math.Sqrt(s.varY)
	if !c037Finite(r) || math.Abs(r) > 1+c037TieTolerance {
		return 0, false
	}
	if r > 1 {
		r = 1
	}
	if r < -1 {
		r = -1
	}
	return r, true
}

type c037Econ struct {
	report C037Economics
	peak   float64
}

func (s *c037Econ) add(direction int, ret, cost float64) {
	s.report.Valid++
	var net float64
	if direction == 0 {
		s.report.Flat++
	} else {
		s.report.Positions++
		if direction > 0 {
			s.report.Longs++
		} else {
			s.report.Shorts++
		}
		net = float64(direction)*ret - cost
		s.report.TotalCostBP += cost
	}
	if net < 0 {
		s.report.Losses++
	}
	if s.report.Valid == 1 || net < s.report.LeftTailBP {
		s.report.LeftTailBP = net
	}
	s.report.TotalNetBP += net
	if s.report.TotalNetBP > s.peak {
		s.peak = s.report.TotalNetBP
	}
	if dd := s.peak - s.report.TotalNetBP; dd > s.report.MaxDrawdownBP {
		s.report.MaxDrawdownBP = dd
	}
}
func (s c037Econ) finish(expected int) C037Economics {
	r := s.report
	r.Expected = expected
	r.Unknown = expected - r.Valid
	if r.Valid > 0 {
		r.Known = true
		r.MeanNetBP = r.TotalNetBP / float64(r.Valid)
	}
	return r
}

func c037Sign(v float64) int {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}

// C037LeadLagDiagnostic is frozen, offline descriptive research only. A
// single common anchor mask is applied to ALL preregistered candidates,
// including opposite/zero directions, so lag selection cannot exploit
// unequal sample counts. Missing and late anchors are retained as counts,
// with missing taking precedence if both categories apply. Economics on
// the common mask is retrospective COMPLETE-CASE conditional arithmetic:
// later outcomes from other lags may decide inclusion. Separate own-eligible
// arithmetic preserves otherwise discarded losses on the same horizon.
// Neither report estimates realized performance in the presence of unknown
// outcomes. No fitted coefficients, selection-to-orders, significance,
// confidence intervals, or causal claim.
func C037LeadLagDiagnostic(cfg C037Config, x, y []C037Observation) (C037Report, error) {
	var zero C037Report
	lags, maxAbs, err := c037Validate(cfg, x, y)
	if err != nil {
		return zero, err
	}
	expected := len(x) - maxAbs
	if expected < 0 {
		expected = 0
	}
	out := C037Report{DatasetVersion: cfg.DatasetVersion, MarketX: cfg.MarketX, MarketY: cfg.MarketY, Partition: cfg.Partition, Cutoff: cfg.Cutoff, ExpectedAnchors: expected, MinCommonSamples: cfg.MinCommonSamples, FirstStart: x[0].Start, LastEnd: x[len(x)-1].End, StepMillis: x[0].End - x[0].Start, FeeBP: cfg.FeeBP, SlippageBP: cfg.SlippageBP, FundingBP: cfg.FundingBP, Lags: make([]C037LagDiagnostic, len(lags))}
	out.EconomicsScope = "CONDITIONAL_COMPLETE_CASES_AND_SEPARATE_ELIGIBLE_PAIRS_NOT_REALIZED_RETURNS"
	masks := make([]bool, expected)
	for i := 0; i < expected; i++ {
		missing, late := false, false
		for _, lag := range lags {
			a, b := c037Pair(x, y, i, lag)
			if !a.Known || !b.Known {
				missing = true
				continue
			}
			if lag != 0 && a.AvailableAt > b.Start {
				late = true
			}
		}
		if missing {
			out.ExcludedMissing++
			continue
		}
		if late {
			out.ExcludedLate++
			continue
		}
		masks[i] = true
		out.CommonAnchors++
	}
	cost := cfg.FeeBP + cfg.SlippageBP + cfg.FundingBP
	bestAbs := -1.0
	bestIndex := -1
	undefined := false
	for j, lag := range lags {
		var corr c037Corr
		var signed, long, flat c037Econ
		var independentSigned, independentLong, independentFlat c037Econ
		absLag := lag
		if absLag < 0 {
			absLag = -absLag
		}
		naturalExpected := len(x) - absLag
		if naturalExpected < 0 {
			naturalExpected = 0
		}
		d := C037LagDiagnostic{Lag: lag, TailOutsideSharedHorizon: naturalExpected - expected}
		for i, valid := range masks {
			a, b := c037Pair(x, y, i, lag)
			if !a.Known || !b.Known {
				d.IndependentMissing++
				continue
			}
			if lag != 0 && a.AvailableAt > b.Start {
				d.IndependentLate++
				continue
			}
			d.IndependentEligible++
			if lag != 0 {
				independentSigned.add(c037Sign(a.ReturnBP), b.ReturnBP, cost)
				independentLong.add(1, b.ReturnBP, cost)
				independentFlat.add(0, b.ReturnBP, cost)
			}
			if !valid {
				d.CrossLagExcludedEligible++
				continue
			}
			corr.add(a.ReturnBP, b.ReturnBP)
			if lag != 0 {
				signed.add(c037Sign(a.ReturnBP), b.ReturnBP, cost)
				long.add(1, b.ReturnBP, cost)
				flat.add(0, b.ReturnBP, cost)
			}
		}
		// Report observed arithmetic even below MinCommonSamples: the
		// sample-size gate governs association and common-case diagnostics,
		// not whether a known individual loss can be retained.
		if lag != 0 {
			d.IndependentSignFollowing = independentSigned.finish(expected)
			d.IndependentAlwaysLong = independentLong.finish(expected)
			d.IndependentAlwaysFlat = independentFlat.finish(expected)
		} else {
			d.IndependentSignFollowing = C037Economics{Expected: expected, Unknown: expected}
			d.IndependentAlwaysLong = d.IndependentSignFollowing
			d.IndependentAlwaysFlat = d.IndependentSignFollowing
		}
		r, known := corr.result()
		if out.CommonAnchors >= cfg.MinCommonSamples && known {
			d.CorrelationKnown = true
			d.Correlation = r
			if ab := math.Abs(r); ab > bestAbs {
				bestAbs = ab
				bestIndex = j
			}
		} else {
			undefined = true
		}
		if lag != 0 && out.CommonAnchors >= cfg.MinCommonSamples {
			d.SignFollowing = signed.finish(expected)
			d.AlwaysLong = long.finish(expected)
			d.AlwaysFlat = flat.finish(expected)
		} else {
			// No simulated result for zero lag or inadequate common sample.
			d.SignFollowing = C037Economics{Expected: expected, Unknown: expected}
			d.AlwaysLong = d.SignFollowing
			d.AlwaysFlat = d.SignFollowing
		}
		out.Lags[j] = d
	}
	switch {
	case out.CommonAnchors < cfg.MinCommonSamples:
		out.Reason = "UNKNOWN_INSUFFICIENT_COMMON_SAMPLES"
	case undefined || bestIndex < 0:
		out.Reason = "UNKNOWN_UNDEFINED_CORRELATION"
	case bestAbs <= c037TieTolerance:
		out.Reason = "UNKNOWN_NO_ASSOCIATION"
	default:
		ties := 0
		for _, d := range out.Lags {
			if math.Abs(math.Abs(d.Correlation)-bestAbs) <= c037TieTolerance {
				ties++
			}
		}
		if ties != 1 {
			out.Reason = "UNKNOWN_TIED_ABSOLUTE_CORRELATION"
		} else {
			out.BestKnown = true
			out.BestLag = out.Lags[bestIndex].Lag
			out.BestCorrelation = out.Lags[bestIndex].Correlation
			out.Reason = "DESCRIPTIVE_UNIQUE_MAXIMUM"
		}
	}
	return out, nil
}
