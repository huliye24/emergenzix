package strategy

import (
	"errors"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const C294Scope = "SYNTHETIC_TRAIN_BLOCK_COMPARISON"
const C294MaxSlots = 8192
const C294MaxRequests = 512
const C294MaxBlock = 256
const C294MaxBP int64 = 1000000000

// Legacy function had no historical distribution; fail closed instead of
// returning a periodically repeated, fabricated return pattern.
func SimulateC294(_ int64, _ int) []float64 { return nil }

type C294Identity struct{ Scope, Source, DatasetVersion, RegimeVersion, Instrument, Venue, CostVersion, Unit string }
type C294Plan struct {
	Identity                                                                  C294Identity
	TrainStart, TrainEnd, TrainCutoff, FrozenAt, DevStart, DevEnd, StepMillis int64
	BlockBars                                                                 int
	JumpAbsGrossBP                                                            int64
	Regimes                                                                   []string
	Requests                                                                  []C294Request
}
type C294Request struct {
	ID, Regime                   string
	Seed                         uint64
	DecisionAt, StateAvailableAt int64
}
type C294TrainingRow struct {
	Identity                                                       C294Identity
	At, StateAvailableAt, OutcomeAvailableAt                       int64
	Regime, Status, Direction                                      string
	GrossKnown, CostKnown                                          bool
	GrossBP, FeeBP, SpreadBP, SlippageBP, FundingBP, FailureCostBP int64
}
type C294Step struct {
	TrainAt                                                               int64
	Regime, Status, Direction                                             string
	GrossKnown, NetKnown                                                  bool
	GrossBP, FeeBP, SpreadBP, SlippageBP, FundingBP, FailureCostBP, NetBP int64
}
type C294Path struct {
	Status                                                                                                            string
	StartAt                                                                                                           int64
	Expected, Observed, GrossKnown, NetKnown, Unknown, Negative, LongestKnownLossRun, JumpCount, Failed, Flat, NoFill int
	FullKnown                                                                                                         bool
	KnownNetBP, FullNetBP, ClosedStepDrawdownBP, WorstNetBP, TailSumBP                                                int64
	TailCount                                                                                                         int
	Steps                                                                                                             []C294Step
}
type C294Result struct {
	RequestID, Regime                                                                              string
	Seed                                                                                           uint64
	ExpectedStarts, EligibleStarts, ConditionalStarts, UnavailableStarts                           int
	NetCompleteStarts, NetUnknownStarts, ConditionalNetCompleteStarts, ConditionalNetUnknownStarts int
	Conditional, Unconditional, NoTrade                                                            C294Path
	PairedKnown                                                                                    bool
	DifferenceBP                                                                                   int64
}
type C294Report struct {
	Scope, Status, ActualOOS                                                                          string
	Identity                                                                                          C294Identity
	ExpectedTrainSlots, ObservedTrainSlots, MissingTrainSlots, LateTrainSlots                         int
	ExpectedStarts, EligibleStarts, UnavailableStarts, ExpectedRequests, PairedKnown, UnknownRequests int
	NetCompleteStarts, NetUnknownStarts                                                               int
	MatchedDeltaBP                                                                                    int64
	FullKnown                                                                                         bool
	Results                                                                                           []C294Result
	ActualVerified                                                                                    bool
}

func c294ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && !strings.EqualFold(s, "unknown") && strings.IndexFunc(s, unicode.IsControl) < 0
}
func c294Signed(x int64) bool { return x >= -C294MaxBP && x <= C294MaxBP }
func c294Cost(x int64) bool   { return x >= 0 && x <= C294MaxBP }

// Frozen splitmix word; same seed selects within each declared universe.
// This is deterministic sampling with replacement, not a fitted probability
// model. Different seeds can legitimately select the same block.
func c294Word(seed uint64) uint64 {
	z := seed + 0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}
func c294UnknownPath(bars int) C294Path {
	return C294Path{Status: "UNKNOWN", Expected: bars, Unknown: bars}
}
func c294StepFrom(r C294TrainingRow) C294Step {
	s := C294Step{TrainAt: r.At, Regime: r.Regime, Status: r.Status, Direction: r.Direction, GrossKnown: r.GrossKnown, GrossBP: r.GrossBP,
		FeeBP: r.FeeBP, SpreadBP: r.SpreadBP, SlippageBP: r.SlippageBP, FundingBP: r.FundingBP, FailureCostBP: r.FailureCostBP}
	switch r.Status {
	case "FLAT", "NO_FILL":
		// A no-position status is not proof that both gross and costs are known zero.
		// Preserve the caller evidence flags and only count net zero when both are known.
		s.NetKnown = r.GrossKnown && r.CostKnown
	case "FILLED", "FAILED":
		s.NetKnown = r.GrossKnown && r.CostKnown
		if s.NetKnown {
			s.NetBP = r.GrossBP - r.FeeBP - r.SpreadBP - r.SlippageBP - r.FundingBP - r.FailureCostBP
		}
	}
	return s
}
func c294Summarize(steps []C294Step, bars int, jump int64, start int64) C294Path {
	p := C294Path{Status: "UNKNOWN", StartAt: start, Expected: bars, Observed: len(steps), Steps: steps}
	var net, peak, dd int64
	run := 0
	known := []int64{}
	for _, s := range steps {
		if s.GrossKnown {
			p.GrossKnown++
			v := s.GrossBP
			if v < 0 {
				v = -v
			}
			if v >= jump {
				p.JumpCount++
			}
		}
		switch s.Status {
		case "FAILED":
			p.Failed++
		case "FLAT":
			p.Flat++
		case "NO_FILL":
			p.NoFill++
		}
		if s.NetKnown {
			p.NetKnown++
			p.KnownNetBP += s.NetBP
			known = append(known, s.NetBP)
			net += s.NetBP
			if net > peak {
				peak = net
			}
			if peak-net > dd {
				dd = peak - net
			}
			if s.NetBP < 0 {
				p.Negative++
				run++
				if run > p.LongestKnownLossRun {
					p.LongestKnownLossRun = run
				}
			} else {
				run = 0
			}
		} else {
			run = 0
		}
	}
	p.Unknown = bars - p.NetKnown
	p.FullKnown = p.NetKnown == bars && len(steps) == bars
	if p.FullKnown {
		p.Status = "SYNTHETIC_PATH_ONLY"
		p.FullNetBP = net
		p.ClosedStepDrawdownBP = dd
		sort.Slice(known, func(i, j int) bool { return known[i] < known[j] })
		p.WorstNetBP = known[0]
		p.TailCount = (bars + 9) / 10
		for _, v := range known[:p.TailCount] {
			p.TailSumBP += v
		}
	}
	return p
}

// AuditC294 draws whole contiguous training blocks, conditioned only on
// the block-start regime known at its decision. A block is never wrapped,
// shifted past a missing slot, or assembled by independent per-step draws.
// The identical frozen request seeds also sample the unconditional universe.
// All returns are caller-supplied synthetic already direction-adjusted
// fixed-notional bps. No real historical/OOS outcomes or strategy selection.
func AuditC294(p C294Plan, rows []C294TrainingRow) (C294Report, error) {
	fail := func() (C294Report, error) {
		return C294Report{Status: "INVALID", ActualOOS: "HOLD"}, errors.New("invalid frozen C294 evidence")
	}
	id := p.Identity
	for _, s := range []string{id.Source, id.DatasetVersion, id.RegimeVersion, id.Instrument, id.Venue, id.CostVersion} {
		if !c294ID(s) {
			return fail()
		}
	}
	if id.Scope != C294Scope || id.Unit != "BP_FIXED_SYNTHETIC_NOTIONAL" || p.TrainStart <= 0 || p.TrainEnd <= p.TrainStart || p.TrainCutoff < p.TrainEnd ||
		p.FrozenAt < p.TrainCutoff || p.DevStart <= p.FrozenAt || p.DevEnd <= p.DevStart || p.StepMillis <= 0 || p.BlockBars <= 0 || p.BlockBars > C294MaxBlock ||
		p.JumpAbsGrossBP <= 0 || !c294Cost(p.JumpAbsGrossBP) || len(p.Regimes) == 0 || len(p.Regimes) > 64 || len(p.Requests) == 0 || len(p.Requests) > C294MaxRequests || len(rows) > C294MaxSlots {
		return fail()
	}
	span := p.TrainEnd - p.TrainStart
	if span%p.StepMillis != 0 || span/p.StepMillis > C294MaxSlots || span/p.StepMillis < int64(p.BlockBars) {
		return fail()
	}
	slots := int(span / p.StepMillis)
	if len(rows) > slots || slots*p.BlockBars > 2_000_000 {
		return fail()
	}
	regimes := map[string]bool{}
	for _, r := range p.Regimes {
		if !c294ID(r) || regimes[r] {
			return fail()
		}
		regimes[r] = true
	}
	ids := map[string]bool{}
	seeds := map[uint64]bool{}
	for _, q := range p.Requests {
		if !c294ID(q.ID) || ids[q.ID] || seeds[q.Seed] || !regimes[q.Regime] || q.DecisionAt < p.DevStart || q.DecisionAt >= p.DevEnd || q.StateAvailableAt <= 0 || q.StateAvailableAt > q.DecisionAt {
			return fail()
		}
		ids[q.ID] = true
		seeds[q.Seed] = true
	}
	table := map[int64]C294TrainingRow{}
	present := map[int64]bool{}
	prev := int64(0)
	late := 0
	for _, r := range rows {
		if r.Identity != id || r.At < p.TrainStart || r.At >= p.TrainEnd || (r.At-p.TrainStart)%p.StepMillis != 0 || r.At <= prev || r.StateAvailableAt <= 0 ||
			r.OutcomeAvailableAt < r.At+p.StepMillis {
			return fail()
		}
		prev = r.At
		// Availability metadata alone identifies ineligible rows. Future
		// outcomes are not examined or incorporated into block selection.
		if r.StateAvailableAt > r.At || r.OutcomeAvailableAt > p.TrainCutoff {
			late++
			continue
		}
		if !regimes[r.Regime] || !c294Signed(r.GrossBP) || !c294Cost(r.FeeBP) || !c294Cost(r.SpreadBP) || !c294Cost(r.SlippageBP) || !c294Signed(r.FundingBP) || !c294Cost(r.FailureCostBP) ||
			(!r.GrossKnown && r.GrossBP != 0) || (!r.CostKnown && (r.FeeBP != 0 || r.SpreadBP != 0 || r.SlippageBP != 0 || r.FundingBP != 0 || r.FailureCostBP != 0)) {
			return fail()
		}
		switch r.Status {
		case "UNKNOWN":
			if r.GrossKnown || r.CostKnown || r.Direction != "" {
				return fail()
			}
		case "FLAT", "NO_FILL":
			if r.Direction != "" || r.GrossBP != 0 || r.FeeBP != 0 || r.SpreadBP != 0 || r.SlippageBP != 0 || r.FundingBP != 0 || r.FailureCostBP != 0 {
				return fail()
			}
		case "FILLED":
			if (r.Direction != "LONG" && r.Direction != "SHORT") || r.FailureCostBP != 0 {
				return fail()
			}
		case "FAILED":
			if r.Direction != "LONG" && r.Direction != "SHORT" {
				return fail()
			}
		default:
			return fail()
		}
		table[r.At] = r
		present[r.At] = true
	}
	expected := slots - p.BlockBars + 1
	starts := []int64{}
	byRegime := map[string][]int64{}
	netCompleteStarts := 0
	netCompleteByRegime := map[string]int{}
	for i := 0; i < expected; i++ {
		start := p.TrainStart + int64(i)*p.StepMillis
		complete, netComplete := true, true
		for j := 0; j < p.BlockBars; j++ {
			at := start + int64(j)*p.StepMillis
			if !present[at] {
				complete = false
				break
			}
			if !c294StepFrom(table[at]).NetKnown {
				netComplete = false
			}
		}
		if complete {
			starts = append(starts, start)
			r := table[start].Regime
			byRegime[r] = append(byRegime[r], start)
			// Keep every observed contiguous block in its original universe,
			// even if its net outcome is unknown. Counting is not filtering.
			if netComplete {
				netCompleteStarts++
				netCompleteByRegime[r]++
			}
		}
	}
	out := C294Report{Identity: id, Scope: C294Scope, Status: "SYNTHETIC_COMPARISON_ONLY", ActualOOS: "HOLD_UNVERIFIED_HISTORY_E0_AND_REAL_OOS", ExpectedTrainSlots: slots, ObservedTrainSlots: len(table), MissingTrainSlots: slots - len(table), LateTrainSlots: late,
		ExpectedStarts: expected, EligibleStarts: len(starts), UnavailableStarts: expected - len(starts), NetCompleteStarts: netCompleteStarts, NetUnknownStarts: len(starts) - netCompleteStarts, ExpectedRequests: len(p.Requests)}
	choose := func(universe []int64, word uint64) C294Path {
		if len(universe) == 0 {
			return c294UnknownPath(p.BlockBars)
		}
		start := universe[word%uint64(len(universe))]
		steps := make([]C294Step, 0, p.BlockBars)
		for j := 0; j < p.BlockBars; j++ {
			steps = append(steps, c294StepFrom(table[start+int64(j)*p.StepMillis]))
		}
		return c294Summarize(steps, p.BlockBars, p.JumpAbsGrossBP, start)
	}
	for _, q := range p.Requests {
		word := c294Word(q.Seed)
		zero := make([]C294Step, p.BlockBars)
		for i := range zero {
			zero[i] = C294Step{Status: "FLAT", GrossKnown: true, NetKnown: true}
		}
		r := C294Result{RequestID: q.ID, Regime: q.Regime, Seed: q.Seed, ExpectedStarts: expected, EligibleStarts: len(starts), ConditionalStarts: len(byRegime[q.Regime]), UnavailableStarts: expected - len(starts), NetCompleteStarts: netCompleteStarts, NetUnknownStarts: len(starts) - netCompleteStarts, ConditionalNetCompleteStarts: netCompleteByRegime[q.Regime], ConditionalNetUnknownStarts: len(byRegime[q.Regime]) - netCompleteByRegime[q.Regime],
			Conditional: choose(byRegime[q.Regime], word), Unconditional: choose(starts, word), NoTrade: c294Summarize(zero, p.BlockBars, p.JumpAbsGrossBP, 0)}
		if r.Conditional.FullKnown && r.Unconditional.FullKnown {
			r.PairedKnown = true
			r.DifferenceBP = r.Conditional.FullNetBP - r.Unconditional.FullNetBP
			out.PairedKnown++
			out.MatchedDeltaBP += r.DifferenceBP
		} else {
			out.UnknownRequests++
		}
		out.Results = append(out.Results, r)
	}
	out.FullKnown = out.PairedKnown == out.ExpectedRequests && out.UnavailableStarts == 0 && out.NetUnknownStarts == 0
	// Incomplete historical block census cannot be mistaken for complete
	// conditional support, even if every sampled synthetic block was known.
	if !out.FullKnown {
		out.Status = "UNKNOWN_INCOMPLETE_BLOCK_EVIDENCE"
	}
	return out, nil
}
