package strategy

import (
	"fmt"
	"math"
	"strings"
)

const C180MaxRows = 4096
const C180MaxPrice int64 = 1_000_000_000_000
const C180MaxBP int64 = 1_000_000

type C180Identity struct{ Scope, Dataset, Version, Instrument, Venue, Source, PriceUnit, ReturnUnit, CostPolicy, StrategyVersion, BenchmarkVersion string }
type C180Plan struct {
	Identity                                                              C180Identity
	FrozenAt, FirstStart, Step, RegimeLookback, Cutoff, RegimeThresholdBP int64
	Expected, EarlyCount                                                  int
}
type C180Outcome struct {
	AvailableAt                           int64
	Status                                string // FILLED, FLAT, NO_FILL, FAILED: synthetic observed outcome only
	Known                                 bool
	GrossBP, FeeBP, FundingBP, SlippageBP int64 // per-period common fixed-notional return, funding may credit
}
type C180Observation struct {
	Identity                                       C180Identity
	Start, RegimeFrom, RegimeTo, RegimeAvailableAt int64
	PastPrice, CurrentPrice                        int64
	Strategy, Benchmark                            C180Outcome
}
type C180Metrics struct {
	NetSumBP, MaxDrawdownBP, WorstPeriodBP int64
	Periods                                int
}
type C180Group struct {
	Phase, Regime                                                                                                                string
	Expected, Paired, Unknown, StrategyFailures, BenchmarkFailures, StrategyFlat, BenchmarkFlat, StrategyNoFill, BenchmarkNoFill int
	Strategy, Benchmark                                                                                                          *C180Metrics
	PairedExcessSumBP                                                                                                            *int64
}
type C180Row struct {
	Start                                                              int64
	Phase, Regime, RegimeEvidence, StrategyEvidence, BenchmarkEvidence string
}
type C180Decay struct {
	Regime, Status                         string
	StrategyMeanDeltaBP, ExcessMeanDeltaBP *float64
}
type C180Report struct {
	Plan                                                                                                                     C180Plan
	Expected, RegimeKnown, RegimeMissing, RegimeLate, Paired, StrategyMissing, StrategyLate, BenchmarkMissing, BenchmarkLate int
	Groups                                                                                                                   []C180Group
	Decay                                                                                                                    []C180Decay
	Rows                                                                                                                     []C180Row
	EarlyOnlyBull, Economics, Evidence                                                                                       string
	ActualVerified                                                                                                           bool
}

func c180Token(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }

type c180Accum struct {
	g                   C180Group
	strategy, benchmark C180Metrics
	sPeak, bPeak        int64
}

func c180Acc(m *C180Metrics, peak *int64, net int64) {
	m.NetSumBP += net
	if m.NetSumBP > *peak {
		*peak = m.NetSumBP
	}
	if dd := *peak - m.NetSumBP; dd > m.MaxDrawdownBP {
		m.MaxDrawdownBP = dd
	}
	if m.Periods == 0 || net < m.WorstPeriodBP {
		m.WorstPeriodBP = net
	}
	m.Periods++
}

// EvaluateC180 classifies each frozen evaluation window from a prior fixed
// market return ending at window start, known by start. It then audits
// matched caller-supplied synthetic strategy/benchmark outcomes after that
// window, not actual trades. Returns are additive fixed-notional BP, not a
// compounded curve. WorstPeriod is the minimum paired period, not VaR.
func EvaluateC180(p C180Plan, rows []C180Observation) (C180Report, error) {
	var z C180Report
	id := p.Identity
	if id.Scope != "SYNTHETIC_HOLDOUT" || id.PriceUnit != "PRICE_TICKS" || id.ReturnUnit != "FIXED_NOTIONAL_BP" || !c180Token(id.Dataset) || !c180Token(id.Version) || !c180Token(id.Instrument) || !c180Token(id.Venue) || !c180Token(id.Source) || !c180Token(id.CostPolicy) || !c180Token(id.StrategyVersion) || !c180Token(id.BenchmarkVersion) || id.StrategyVersion == id.BenchmarkVersion || p.Expected < 2 || p.Expected > C180MaxRows || len(rows) > C180MaxRows || p.EarlyCount < 1 || p.EarlyCount >= p.Expected || p.Step <= 0 || p.RegimeLookback <= 0 || p.FirstStart < p.RegimeLookback || p.FirstStart%p.Step != 0 || p.FrozenAt < 0 || p.FrozenAt > p.FirstStart || p.RegimeThresholdBP < 1 || p.RegimeThresholdBP > 10000 {
		return z, fmt.Errorf("invalid frozen C180 protocol")
	}
	if int64(p.Expected) > (math.MaxInt64-p.FirstStart)/p.Step {
		return z, fmt.Errorf("grid overflow")
	}
	lastEnd := p.FirstStart + int64(p.Expected)*p.Step
	if p.Cutoff < lastEnd {
		return z, fmt.Errorf("invalid cutoff")
	}
	type indexed struct{ regime, strategy, benchmark *C180Observation }
	by := map[int64]indexed{}
	for _, v := range rows {
		rm := v.RegimeAvailableAt != 0 && v.RegimeAvailableAt <= p.Cutoff
		sr := v.Strategy.AvailableAt != 0 && v.Strategy.AvailableAt <= p.Cutoff
		br := v.Benchmark.AvailableAt != 0 && v.Benchmark.AvailableAt <= p.Cutoff
		if !rm && !sr && !br {
			continue
		}
		if v.Identity != id || v.Start < p.FirstStart || v.Start >= lastEnd || (v.Start-p.FirstStart)%p.Step != 0 {
			return z, fmt.Errorf("visible identity/grid mismatch")
		}
		q := by[v.Start]
		copy := v
		if rm {
			if q.regime != nil || v.RegimeFrom != v.Start-p.RegimeLookback || v.RegimeTo != v.Start || v.RegimeAvailableAt < v.RegimeTo {
				return z, fmt.Errorf("invalid market regime receipt")
			}
			q.regime = &copy
		}
		if sr {
			if q.strategy != nil || v.Strategy.AvailableAt < v.Start+p.Step {
				return z, fmt.Errorf("invalid strategy outcome receipt")
			}
			q.strategy = &copy
		}
		if br {
			if q.benchmark != nil || v.Benchmark.AvailableAt < v.Start+p.Step {
				return z, fmt.Errorf("invalid benchmark outcome receipt")
			}
			q.benchmark = &copy
		}
		by[v.Start] = q
	}
	out := C180Report{Plan: p, Expected: p.Expected, EarlyOnlyBull: "UNKNOWN", Economics: "SYNTHETIC_FIXED_NOTIONAL_BP_ONLY", Evidence: "UNVERIFIED_CALLER_FIXTURE"}
	acc := map[string]*c180Accum{}
	for _, phase := range []string{"EARLY", "LATE"} {
		for _, regime := range []string{"BULL", "BEAR", "RANGE", "UNKNOWN"} {
			acc[phase+"/"+regime] = &c180Accum{g: C180Group{Phase: phase, Regime: regime}}
		}
	}
	get := func(v *C180Observation, strategy bool) (string, int64, bool) {
		if v == nil {
			return "MISSING", 0, true
		}
		a := v.Benchmark
		if strategy {
			a = v.Strategy
		}
		if a.Status != "FILLED" && a.Status != "FLAT" && a.Status != "NO_FILL" && a.Status != "FAILED" {
			return "", 0, false
		}
		if !a.Known {
			if a.GrossBP != 0 || a.FeeBP != 0 || a.FundingBP != 0 || a.SlippageBP != 0 {
				return "", 0, false
			}
			if a.Status == "FAILED" {
				return "FAILED", 0, true
			}
			return "UNKNOWN_OUTCOME", 0, true
		}
		if a.Status == "FAILED" {
			return "", 0, false
		}
		if a.GrossBP < -C180MaxBP || a.GrossBP > C180MaxBP || a.FeeBP < 0 || a.FeeBP > C180MaxBP || a.FundingBP < -C180MaxBP || a.FundingBP > C180MaxBP || a.SlippageBP < 0 || a.SlippageBP > C180MaxBP {
			return "", 0, false
		}
		if a.Status != "FILLED" && (a.GrossBP != 0 || a.FeeBP != 0 || a.FundingBP != 0 || a.SlippageBP != 0) {
			return "", 0, false
		}
		return a.Status, a.GrossBP - a.FeeBP - a.FundingBP - a.SlippageBP, true
	}
	// Each known timely endpoint belongs to one pinned market/version.
	endpoints := map[int64]int64{}
	for i := 0; i < p.Expected; i++ {
		start := p.FirstStart + int64(i)*p.Step
		phase := "LATE"
		if i < p.EarlyCount {
			phase = "EARLY"
		}
		v := by[start]
		row := C180Row{Start: start, Phase: phase, Regime: "UNKNOWN", RegimeEvidence: "MISSING"}
		if v.regime == nil {
			out.RegimeMissing++
		} else if v.regime.RegimeAvailableAt > start {
			out.RegimeLate++
			row.RegimeEvidence = "LATE"
		} else {
			a, b := v.regime.PastPrice, v.regime.CurrentPrice
			if a <= 0 || a > C180MaxPrice || b <= 0 || b > C180MaxPrice {
				return z, fmt.Errorf("invalid available regime prices")
			}
			// Check only endpoints known at this window's start. Late or
			// missing payloads cannot introduce a conflict.
			for _, e := range [2]struct{ at, price int64 }{{v.regime.RegimeFrom, a}, {v.regime.RegimeTo, b}} {
				if old, exists := endpoints[e.at]; exists && old != e.price {
					return z, fmt.Errorf("contradictory known market endpoint")
				}
				endpoints[e.at] = e.price
			}
			d := b - a
			row.Regime = "RANGE"
			if d > 0 && d*10000 >= a*p.RegimeThresholdBP {
				row.Regime = "BULL"
			} else if d < 0 && -d*10000 >= a*p.RegimeThresholdBP {
				row.Regime = "BEAR"
			}
			row.RegimeEvidence = "KNOWN_AT_START"
			out.RegimeKnown++
		}
		s, snet, ok := get(v.strategy, true)
		if !ok {
			return z, fmt.Errorf("invalid strategy outcome")
		}
		b, bnet, ok := get(v.benchmark, false)
		if !ok {
			return z, fmt.Errorf("invalid benchmark outcome")
		}
		row.StrategyEvidence = s
		row.BenchmarkEvidence = b
		if s == "MISSING" {
			out.StrategyMissing++
		}
		if b == "MISSING" {
			out.BenchmarkMissing++
		}
		// Outcomes are evaluated retrospectively through cutoff; any receipt
		// arriving after its own end is recorded as delayed, not read by a decision.
		if v.strategy != nil && v.strategy.Strategy.AvailableAt > start+p.Step {
			out.StrategyLate++
		}
		if v.benchmark != nil && v.benchmark.Benchmark.AvailableAt > start+p.Step {
			out.BenchmarkLate++
		}
		a := acc[phase+"/"+row.Regime]
		a.g.Expected++
		if s == "FAILED" {
			a.g.StrategyFailures++
		}
		if b == "FAILED" {
			a.g.BenchmarkFailures++
		}
		if s == "FLAT" {
			a.g.StrategyFlat++
		}
		if b == "FLAT" {
			a.g.BenchmarkFlat++
		}
		if s == "NO_FILL" {
			a.g.StrategyNoFill++
		}
		if b == "NO_FILL" {
			a.g.BenchmarkNoFill++
		}
		known := func(status string) bool { return status == "FILLED" || status == "FLAT" || status == "NO_FILL" }
		if row.Regime != "UNKNOWN" && known(s) && known(b) {
			a.g.Paired++
			out.Paired++
			c180Acc(&a.strategy, &a.sPeak, snet)
			c180Acc(&a.benchmark, &a.bPeak, bnet)
		} else {
			a.g.Unknown++
		}
		out.Rows = append(out.Rows, row)
	}
	for _, phase := range []string{"EARLY", "LATE"} {
		for _, regime := range []string{"BULL", "BEAR", "RANGE", "UNKNOWN"} {
			a := acc[phase+"/"+regime]
			// No partial economic metrics if the expected group's paired census is
			// incomplete, or any window in the phase has unknown regime membership.
			if regime != "UNKNOWN" && a.g.Expected > 0 && a.g.Paired == a.g.Expected && acc[phase+"/UNKNOWN"].g.Expected == 0 {
				s, b := a.strategy, a.benchmark
				v := s.NetSumBP - b.NetSumBP
				a.g.Strategy = &s
				a.g.Benchmark = &b
				a.g.PairedExcessSumBP = &v
			}
			out.Groups = append(out.Groups, a.g)
		}
	}
	for _, regime := range []string{"BULL", "BEAR", "RANGE"} {
		early, late := acc["EARLY/"+regime].g, acc["LATE/"+regime].g
		d := C180Decay{Regime: regime, Status: "UNKNOWN"}
		if early.Strategy != nil && late.Strategy != nil {
			en, ln := int64(early.Strategy.Periods), int64(late.Strategy.Periods)
			numerator := late.Strategy.NetSumBP*en - early.Strategy.NetSumBP*ln
			excessNumerator := *late.PairedExcessSumBP*en - *early.PairedExcessSumBP*ln
			x, y := float64(numerator)/float64(en*ln), float64(excessNumerator)/float64(en*ln)
			d.StrategyMeanDeltaBP = &x
			d.ExcessMeanDeltaBP = &y
			d.Status = "UNCHANGED_SYNTHETIC"
			if numerator < 0 {
				d.Status = "LOWER_LATE_SYNTHETIC"
			} else if numerator > 0 {
				d.Status = "HIGHER_LATE_SYNTHETIC"
			}
		}
		out.Decay = append(out.Decay, d)
	}
	bull, bear, rangeG := acc["EARLY/BULL"].g, acc["EARLY/BEAR"].g, acc["EARLY/RANGE"].g
	if bull.Strategy != nil && bear.Strategy != nil && rangeG.Strategy != nil {
		bs, be, ra := bull.Strategy.NetSumBP, bear.Strategy.NetSumBP, rangeG.Strategy.NetSumBP
		out.EarlyOnlyBull = "NOT_SUPPORTED"
		if bs+be+ra > 0 && bs > 0 && be <= 0 && ra <= 0 {
			out.EarlyOnlyBull = "SUPPORTED_DESCRIPTIVE_ONLY"
		}
	}
	return out, nil
}
