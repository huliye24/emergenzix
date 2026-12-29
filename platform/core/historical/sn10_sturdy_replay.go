package historical

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// SN10 models synthetic unlevered long-only, close-to-close research
// allocations. Initial holdings are all cash for every arm; every rebalance
// trades from drifted pre-period holdings to explicit target weights.
// Half-L1 includes cash and is one-sided turnover. Cost is deducted before
// the period's return, and target weights apply to remaining equity.
const SN10MaxAssets = 128
const SN10MaxPeriods = 4096
const SN10WeightTolerance = 1e-12

type SN10ReplayPeriod struct {
	StartUTC, EndUTC     int64 // half-open UTC epoch seconds
	ReturnAvailableAtUTC int64
	Returns              map[string]float64 // complete realized simple returns
	CashReturnKnown      bool
	CashReturn           float64 // explicit, including zero
	Rebalance            bool
	TargetAvailableAtUTC int64 // <= start on rebalances only
	TargetWeights        map[string]float64
	TargetCashWeight     float64
}
type SN10ReplayConfig struct {
	LogicalExperimentKey       string // caller supplied #1471 logical key, not certification
	Assets                     []string
	InitialEquity, SideCostBps float64
	EvaluationCutoffUTC        int64
	Periods                    []SN10ReplayPeriod
}
type SN10ReplayStep struct {
	StartUTC, EndUTC                            int64
	Rebalanced                                  bool
	BeforeWeights, AppliedWeights, AfterWeights []float64 // canonical assets then cash
	TargetWeights                               []float64 // nil when no rebalance
	Turnover, Cost, CostFraction                float64
	GrossReturn, NetReturn                      float64
	EquityBefore, EquityAfterCost, EquityAfter  float64
}
type SN10ReplayArm struct {
	Steps                         []SN10ReplayStep
	EquityPath                    []float64
	CumulativeReturn, MaxDrawdown float64
}
type SN10ReplayResult struct {
	LogicalExperimentKey       string
	Assets                     []string // sorted, cash is final implicit column
	InitialEquity, SideCostBps float64
	PeriodCount                int
	Candidate, Equal, Cash     SN10ReplayArm
	BaselineDiff               float64
}

// ReplayResult retains the legacy API fields; Detailed exposes actual account-
// free synthetic calculations, including the same explicit zero cash return.
type ReplayResult struct {
	CandidatePeriodReturns, EqualPeriodReturns, CashPeriodReturns                []float64
	CandidateCumReturn, EqualCumReturn, CashCumReturn, MaxDrawdown, BaselineDiff float64
	Detailed                                                                     SN10ReplayResult
}

func sn10Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
func sn10Name(s string) bool {
	if len(s) == 0 || len(s) > 128 || strings.TrimSpace(s) != s || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if r < 32 || r == 127 {
			return false
		}
	}
	return true
}
func sn10Time(s int64) bool {
	if s <= 0 {
		return false
	}
	t := time.Unix(s, 0).UTC()
	return t.Year() >= 1970 && t.Year() <= 9999 && t.Unix() == s
}
func sn10Key(s string) bool {
	if len(s) != 64 || strings.Trim(s, "0") == "" {
		return false
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return true
}
func sn10Copy(w []float64) []float64 { return append([]float64(nil), w...) }
func sn10Weights(w []float64) ([]float64, error) {
	s := 0.0
	for _, v := range w {
		if !sn10Finite(v) || v < 0 || v > 1 {
			return nil, errors.New("invalid weight")
		}
		s += v
	}
	if !sn10Finite(s) || math.Abs(s-1) > SN10WeightTolerance {
		return nil, errors.New("weights do not conserve unit capital")
	}
	// Canonicalize only rounding-level discrepancy, never an overweight book.
	out := make([]float64, len(w))
	for i, v := range w {
		out[i] = v / s
		if v > 0 && out[i] == 0 {
			return nil, errors.New("normalized positive weight cannot be represented")
		}
	}
	return out, nil
}
func sn10Target(assets []string, m map[string]float64, cash float64) ([]float64, error) {
	if len(m) != len(assets) {
		return nil, errors.New("target does not match exact universe")
	}
	w := make([]float64, len(assets)+1)
	for i, id := range assets {
		v, ok := m[id]
		if !ok {
			return nil, errors.New("missing target pool")
		}
		w[i] = v
	}
	w[len(assets)] = cash
	return sn10Weights(w)
}
func sn10Turnover(a, b []float64) float64 {
	s := 0.0
	for i, v := range a {
		s += math.Abs(v - b[i])
	}
	half := s / 2
	if s > 0 && half == 0 {
		return math.NaN()
	}
	return half
}

// Shared charge validation prevents positive unrepresentable fees from
// becoming apparent zero-cost trades in either the replay or legacy helper.
func sn10Charge(equity, turnover, sideCostBps float64) (float64, float64, error) {
	if !sn10Finite(turnover) || turnover < 0 || turnover > 1+SN10WeightTolerance {
		return 0, 0, errors.New("invalid or nonrepresentable turnover")
	}
	if turnover > 1 {
		turnover = 1
	}
	fraction := turnover * (sideCostBps / 10000)
	cost := equity * fraction
	if !sn10Finite(cost) || !sn10Finite(fraction) || fraction < 0 || fraction >= 1 {
		return 0, 0, errors.New("cost exhausts equity")
	}
	if turnover > 0 && sideCostBps > 0 && (fraction == 0 || cost == 0) {
		return 0, 0, errors.New("cost cannot be represented")
	}
	afterCost := equity - cost
	if !sn10Finite(afterCost) || afterCost <= 0 || (cost > 0 && afterCost == equity) {
		return 0, 0, errors.New("nonrepresentable post-cost equity")
	}
	return cost, afterCost, nil
}

func sn10Step(arm *SN10ReplayArm, before []float64, target []float64, p SN10ReplayPeriod, returns []float64, sideCostBps float64) ([]float64, error) {
	equity := arm.EquityPath[len(arm.EquityPath)-1]
	applied := before
	turnover := 0.0
	if p.Rebalance {
		applied = target
		turnover = sn10Turnover(before, target)
	}
	// Minor floating error in unit-sum normalisation is bounded by tolerance.
	if !sn10Finite(turnover) || turnover < 0 || turnover > 1+SN10WeightTolerance {
		return nil, errors.New("invalid turnover")
	}
	if turnover > 1 {
		turnover = 1
	}
	cost, afterCost, err := sn10Charge(equity, turnover, sideCostBps)
	if err != nil {
		return nil, err
	}
	growth := 0.0
	commonSet, sameGrowth := false, true
	commonGrowth := 0.0
	drift := make([]float64, len(applied))
	for i, w := range applied {
		factor := 1 + returns[i]
		if w > 0 {
			if !commonSet {
				commonGrowth = factor
				commonSet = true
			} else if factor != commonGrowth {
				sameGrowth = false
			}
		}
		gain := w * factor
		if !sn10Finite(gain) || gain < 0 || (w > 0 && factor > 0 && gain == 0) {
			return nil, errors.New("nonfinite or nonrepresentable positive holding growth")
		}
		drift[i] = gain
		growth += gain
	}
	if commonSet && sameGrowth {
		growth = commonGrowth
	}
	if !sn10Finite(growth) || growth <= 0 {
		return nil, errors.New("nonpositive or nonfinite portfolio growth")
	}
	after := afterCost * growth
	if !sn10Finite(after) || after <= 0 {
		return nil, errors.New("nonpositive or nonfinite equity")
	}
	var canon []float64
	if commonSet && sameGrowth {
		canon = sn10Copy(applied)
	} else {
		for i := range drift {
			previous := drift[i]
			drift[i] /= growth
			if previous > 0 && drift[i] == 0 {
				return nil, errors.New("nonrepresentable positive drift weight")
			}
		}
		var err error
		canon, err = sn10Weights(drift)
		if err != nil {
			return nil, err
		}
	}
	gross := growth - 1
	net := after/equity - 1
	if !sn10Finite(gross) || !sn10Finite(net) {
		return nil, errors.New("nonfinite return")
	}
	step := SN10ReplayStep{StartUTC: p.StartUTC, EndUTC: p.EndUTC, Rebalanced: p.Rebalance, BeforeWeights: sn10Copy(before), AppliedWeights: sn10Copy(applied), AfterWeights: sn10Copy(canon), Turnover: turnover, Cost: cost, CostFraction: cost / equity, GrossReturn: gross, NetReturn: net, EquityBefore: equity, EquityAfterCost: afterCost, EquityAfter: after}
	if p.Rebalance {
		step.TargetWeights = sn10Copy(target)
	}
	arm.Steps = append(arm.Steps, step)
	arm.EquityPath = append(arm.EquityPath, after)
	return canon, nil
}
func sn10Finish(arm *SN10ReplayArm) error {
	peak := arm.EquityPath[0]
	// Include the known cost event before each end mark, in modeled order.
	// No claim about unobserved intraperiod equity path.
	for _, step := range arm.Steps {
		for _, v := range []float64{step.EquityAfterCost, step.EquityAfter} {
			if v > peak {
				peak = v
			}
			dd := 1 - v/peak
			if dd > arm.MaxDrawdown {
				arm.MaxDrawdown = dd
			}
		}
	}
	arm.CumulativeReturn = arm.EquityPath[len(arm.EquityPath)-1]/arm.EquityPath[0] - 1
	if !sn10Finite(arm.CumulativeReturn) || !sn10Finite(arm.MaxDrawdown) {
		return errors.New("invalid cumulative metrics")
	}
	return nil
}

func ReplaySturdyAllocationV2(cfg SN10ReplayConfig) (SN10ReplayResult, error) {
	if !sn10Key(cfg.LogicalExperimentKey) {
		return SN10ReplayResult{}, errors.New("missing frozen experiment key")
	}
	return sn10Replay(cfg)
}
func sn10Replay(cfg SN10ReplayConfig) (SN10ReplayResult, error) {
	if len(cfg.Assets) == 0 || len(cfg.Assets) > SN10MaxAssets || len(cfg.Periods) == 0 || len(cfg.Periods) > SN10MaxPeriods || !sn10Finite(cfg.InitialEquity) || cfg.InitialEquity <= 0 || !sn10Finite(cfg.SideCostBps) || cfg.SideCostBps < 0 || cfg.SideCostBps > 10000 || !sn10Time(cfg.EvaluationCutoffUTC) {
		return SN10ReplayResult{}, errors.New("invalid experiment dimensions, equity, cost or cutoff")
	}
	assets := append([]string(nil), cfg.Assets...)
	for _, s := range assets {
		if !sn10Name(s) {
			return SN10ReplayResult{}, errors.New("invalid asset identity")
		}
	}
	sort.Strings(assets)
	for i := 1; i < len(assets); i++ {
		if assets[i] == assets[i-1] {
			return SN10ReplayResult{}, errors.New("duplicate asset")
		}
	}
	n := len(assets)
	result := SN10ReplayResult{LogicalExperimentKey: cfg.LogicalExperimentKey, Assets: assets, InitialEquity: cfg.InitialEquity, SideCostBps: cfg.SideCostBps, PeriodCount: len(cfg.Periods)}
	startCash := make([]float64, n+1)
	startCash[n] = 1
	equal := make([]float64, n+1)
	for i := 0; i < n; i++ {
		equal[i] = 1 / float64(n)
	}
	var err error
	equal, err = sn10Weights(equal)
	if err != nil {
		return SN10ReplayResult{}, err
	}
	arms := []*SN10ReplayArm{&result.Candidate, &result.Equal, &result.Cash}
	names := []string{"candidate", "equal", "cash"}
	current := [][]float64{sn10Copy(startCash), sn10Copy(startCash), sn10Copy(startCash)}
	for _, arm := range arms {
		arm.EquityPath = []float64{cfg.InitialEquity}
	}
	var previousEnd, latestMarkAvailable int64
	failure := func(i int, why string) (SN10ReplayResult, error) {
		return SN10ReplayResult{}, fmt.Errorf("period %d of %d: %s", i+1, len(cfg.Periods), why)
	}
	for i, p := range cfg.Periods {
		if !sn10Time(p.StartUTC) || !sn10Time(p.EndUTC) || !sn10Time(p.ReturnAvailableAtUTC) || p.StartUTC >= p.EndUTC || (i > 0 && p.StartUTC != previousEnd) || p.ReturnAvailableAtUTC < p.EndUTC || p.ReturnAvailableAtUTC > cfg.EvaluationCutoffUTC {
			return failure(i, "duplicate, gap, unordered or immature interval")
		}
		previousEnd = p.EndUTC
		if len(p.Returns) != n || !p.CashReturnKnown || !sn10Finite(p.CashReturn) || p.CashReturn < -1 {
			return failure(i, "missing, malformed or nonfinite returns")
		}
		returns := make([]float64, n+1)
		for j, id := range assets {
			v, ok := p.Returns[id]
			if !ok || !sn10Finite(v) || v < -1 {
				return failure(i, "invalid or missing asset return")
			}
			returns[j] = v
		}
		returns[n] = p.CashReturn
		targets := [][]float64{nil, nil, nil}
		if p.Rebalance {
			if latestMarkAvailable > p.StartUTC {
				return failure(i, "prior drift/mark unavailable at rebalance decision")
			}
			if !sn10Time(p.TargetAvailableAtUTC) || p.TargetAvailableAtUTC > p.StartUTC {
				return failure(i, "target unavailable at decision")
			}
			targets[0], err = sn10Target(assets, p.TargetWeights, p.TargetCashWeight)
			if err != nil {
				return failure(i, err.Error())
			}
			targets[1], targets[2] = equal, startCash
		} else if len(p.TargetWeights) != 0 || p.TargetAvailableAtUTC != 0 || p.TargetCashWeight != 0 {
			return failure(i, "target supplied without rebalance")
		}
		// No candidate or control arm is silently filtered. One failed arm makes
		// the paired comparison invalid; the error retains arm, period and denominator.
		for j, arm := range arms {
			current[j], err = sn10Step(arm, current[j], targets[j], p, returns, cfg.SideCostBps)
			if err != nil {
				return failure(i, names[j]+": "+err.Error())
			}
		}
		if p.ReturnAvailableAtUTC > latestMarkAvailable {
			latestMarkAvailable = p.ReturnAvailableAtUTC
		}
	}
	for j, arm := range arms {
		if err := sn10Finish(arm); err != nil {
			return failure(len(cfg.Periods)-1, names[j]+": "+err.Error())
		}
	}
	result.BaselineDiff = result.Candidate.CumulativeReturn - result.Equal.CumulativeReturn
	if !sn10Finite(result.BaselineDiff) {
		return failure(len(cfg.Periods)-1, "nonfinite baseline difference")
	}
	return result, nil
}

// Legacy adapter: cash is initial EQUITY (not a hidden cash weight), weights
// are explicit asset fractions and the residual is cash. Constant targets
// are restored at every synthetic period start, with the same cost model in
// all arms. Cash earns explicitly zero. Ordinal fixture timestamps carry no
// real PIT or experiment-identity claim; use V2 for actual frozen metadata.
func ReplaySturdyAllocation(weightMap map[string]float64, cash float64, poolReturns [][]float64, poolNames []string, sideCostBps float64) (ReplayResult, error) {
	if len(poolNames) == 0 || len(poolNames) > SN10MaxAssets || len(weightMap) != len(poolNames) || len(poolReturns) == 0 || len(poolReturns) > SN10MaxPeriods {
		return ReplayResult{}, errors.New("invalid legacy dimensions")
	}
	sum, comp := 0.0, 0.0
	for _, name := range poolNames {
		w, ok := weightMap[name]
		if !ok || !sn10Finite(w) || w < 0 || w > 1 {
			return ReplayResult{}, errors.New("invalid legacy weights")
		}
		y := w - comp
		next := sum + y
		comp = (next - sum) - y
		sum = next
	}
	if !sn10Finite(sum) || sum > 1+SN10WeightTolerance {
		return ReplayResult{}, errors.New("overweight legacy portfolio")
	}
	cashWeight := 1 - sum
	if cashWeight < 0 {
		cashWeight = 0
	}
	cfg := SN10ReplayConfig{Assets: poolNames, InitialEquity: cash, SideCostBps: sideCostBps, EvaluationCutoffUTC: int64(len(poolReturns) + 1), Periods: make([]SN10ReplayPeriod, len(poolReturns))}
	for i, row := range poolReturns {
		if len(row) != len(poolNames) {
			return ReplayResult{}, errors.New("legacy return length mismatch")
		}
		m := make(map[string]float64, len(row))
		for j, v := range row {
			m[poolNames[j]] = v
		}
		cfg.Periods[i] = SN10ReplayPeriod{StartUTC: int64(i + 1), EndUTC: int64(i + 2), ReturnAvailableAtUTC: int64(i + 2), Returns: m, CashReturnKnown: true, CashReturn: 0, Rebalance: true, TargetAvailableAtUTC: int64(i + 1), TargetWeights: weightMap, TargetCashWeight: cashWeight}
	}
	detailed, err := sn10Replay(cfg)
	if err != nil {
		return ReplayResult{}, err
	}
	r := ReplayResult{CandidateCumReturn: detailed.Candidate.CumulativeReturn, EqualCumReturn: detailed.Equal.CumulativeReturn, CashCumReturn: detailed.Cash.CumulativeReturn, MaxDrawdown: detailed.Candidate.MaxDrawdown, BaselineDiff: detailed.BaselineDiff, Detailed: detailed}
	for i := range detailed.Candidate.Steps {
		r.CandidatePeriodReturns = append(r.CandidatePeriodReturns, detailed.Candidate.Steps[i].NetReturn)
		r.EqualPeriodReturns = append(r.EqualPeriodReturns, detailed.Equal.Steps[i].NetReturn)
		r.CashPeriodReturns = append(r.CashPeriodReturns, detailed.Cash.Steps[i].NetReturn)
	}
	return r, nil
}

// MinusHalfCost expects complete vectors including cash and pre-trade equity.
// Invalid inputs yield NaN (legacy signature has no error channel), never a
// misleading zero. The replay itself validates and reports actual deducted cost.
func MinusHalfCost(prevWeights, newWeights []float64, cash, sideCostBps float64) float64 {
	if len(prevWeights) != len(newWeights) || len(prevWeights) < 2 || len(prevWeights) > SN10MaxAssets+1 || !sn10Finite(cash) || cash <= 0 || !sn10Finite(sideCostBps) || sideCostBps < 0 || sideCostBps > 10000 {
		return math.NaN()
	}
	a, e := sn10Weights(prevWeights)
	if e != nil {
		return math.NaN()
	}
	b, e := sn10Weights(newWeights)
	if e != nil {
		return math.NaN()
	}
	cost, _, err := sn10Charge(cash, sn10Turnover(a, b), sideCostBps)
	if err != nil {
		return math.NaN()
	}
	return cost
}
