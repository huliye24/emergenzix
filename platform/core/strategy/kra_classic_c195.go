package strategy

import (
	"errors"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"sort"
	"strings"
)

// Legacy registration-shaped adapter is deliberately inert; this card is
// offline hypothesis diagnostics only, never an execution-facing decision.
type C195 struct{}

func (C195) ID() string                                      { return "C195" }
func (C195) Version() int                                    { return 1 }
func (C195) OnBar(_ Context, _ domain.Bar) []domain.Decision { return nil }

const c195MaxTrials = 256
const c195MaxSlots = 4096
const c195MaxPrice int64 = 1000000000
const c195MaxTime int64 = 253402300799999

// All prices/costs are integer quote ticks per one synthetic unit of the
// declared instrument. Costs are explicit round-trip: fee, slippage, and
// signed funding cost. This is a frozen hypothetical mark-fill convention,
// NOT proof of actual quotes/fills, a person's strategy or trading advice.
type C195Plan struct {
	Partition, DatasetSHA, SourceSHA, Instrument, PriceUnit, RuleVersion, FillConvention       string
	FrozenAt, Cutoff, Step, Level, TouchTolerance, Rebound, Invalidate, Fee, Slippage, Funding int64
	Side                                                                                       int // +1 support rebound, -1 mirrored resistance
	Slots, MaxWait, Hold                                                                       int
	TrialStarts                                                                                []int64
}
type C195Slot struct {
	At, AvailableAt, Price            int64
	MarkKnown, FillKnown, FillAllowed bool
}
type C195Trial struct {
	Start                                                     int64
	DatasetSHA, SourceSHA, Instrument, PriceUnit, RuleVersion string
	Slots                                                     []C195Slot
}
type C195Outcome struct {
	Status                                          string // CLOSED, NO_SIGNAL, NO_FILL, UNKNOWN, OPEN_UNKNOWN
	SignalAt, EntryAt, ExitAt, GrossTicks, NetTicks int64
	NetKnown, FailedGross                           bool
}
type C195TrialResult struct {
	Start         int64
	First, Second C195Outcome
}
type C195ArmSummary struct {
	Expected, Known, Signals, Closed, NoSignal, NoFill, Unknown, FailedGross, TailCount int
	NetTicks, ClosedPathDrawdownTicks, WorstTicks, TailSumTicks                         int64
	Complete                                                                            bool // aggregate fields are meaningful only when complete
}
type C195Report struct {
	Scope, Empirical, EconomicStatus, SourceRuleStatus        string
	DatasetSHA, SourceSHA, Instrument, PriceUnit, RuleVersion string
	First, Second                                             C195ArmSummary
	PairedKnown                                               int
	PairedDifferenceTicks                                     int64
	PairedComplete                                            bool
	Trials                                                    []C195TrialResult
}

func c195SHA(s string) bool {
	if len(s) != 64 || s == strings.Repeat("0", 64) {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}
func c195ID(s string) bool  { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c195Time(t int64) bool { return t > 0 && t <= c195MaxTime }
func c195Signals(p C195Plan, rows []C195Slot) (int, int) {
	first, second := -1, -1
	state := 0
	for i, r := range rows {
		if first >= 0 && i-first > p.MaxWait {
			break
		}
		if !r.MarkKnown || r.AvailableAt != r.At {
			if first < 0 {
				first = -2
			}
			second = -2
			break
		}
		d := int64(p.Side) * (r.Price - p.Level)
		if state != 0 && d < -p.Invalidate {
			break
		}
		touch := d >= -p.TouchTolerance && d <= p.TouchTolerance
		switch state {
		case 0:
			if touch {
				state = 1
			}
		case 1:
			if d >= p.Rebound {
				first = i
				state = 2
			}
		case 2:
			if touch {
				state = 3
			}
		case 3:
			if d >= p.Rebound {
				second = i
				return first, second
			}
		}
	}
	return first, second
}
func c195Outcome(p C195Plan, rows []C195Slot, i int) C195Outcome {
	if i == -2 {
		return C195Outcome{Status: "UNKNOWN"}
	}
	if i == -1 {
		return C195Outcome{Status: "NO_SIGNAL", NetKnown: true}
	}
	r := C195Outcome{Status: "UNKNOWN", SignalAt: rows[i].At}
	j := i + 1
	k := j + p.Hold
	if j >= len(rows) {
		return r
	}
	entry := rows[j]
	r.EntryAt = entry.At
	if !entry.FillKnown || entry.AvailableAt != entry.At {
		return r
	}
	if !entry.FillAllowed {
		r.Status = "NO_FILL"
		r.NetKnown = true
		return r
	}
	if !entry.MarkKnown {
		return r
	}
	r.Status = "OPEN_UNKNOWN"
	if k >= len(rows) {
		return r
	}
	exit := rows[k]
	r.ExitAt = exit.At
	if !exit.MarkKnown || !exit.FillKnown || !exit.FillAllowed || exit.AvailableAt != exit.At {
		return r
	}
	r.GrossTicks = int64(p.Side) * (exit.Price - entry.Price)
	r.NetTicks = r.GrossTicks - p.Fee - p.Slippage - p.Funding
	r.Status = "CLOSED"
	r.NetKnown = true
	r.FailedGross = r.GrossTicks <= 0
	return r
}
func c195Summary(a []C195Outcome) C195ArmSummary {
	r := C195ArmSummary{Expected: len(a)}
	nets := make([]int64, 0, len(a))
	var net, peak, dd int64
	for _, x := range a {
		if x.SignalAt != 0 {
			r.Signals++
		}
		switch x.Status {
		case "CLOSED":
			r.Closed++
		case "NO_SIGNAL":
			r.NoSignal++
		case "NO_FILL":
			r.NoFill++
		default:
			r.Unknown++
		}
		if x.FailedGross {
			r.FailedGross++
		}
		if x.NetKnown {
			r.Known++
			nets = append(nets, x.NetTicks)
			net += x.NetTicks
			if net > peak {
				peak = net
			}
			if peak-net > dd {
				dd = peak - net
			}
		}
	}
	if r.Expected > 0 && r.Known == r.Expected {
		r.Complete = true
		r.NetTicks = net
		r.ClosedPathDrawdownTicks = dd
		sort.Slice(nets, func(i, j int) bool { return nets[i] < nets[j] })
		r.WorstTicks = nets[0]
		r.TailCount = (len(nets) + 9) / 10
		for _, x := range nets[:r.TailCount] {
			r.TailSumTicks += x
		}
	}
	return r
}

// C195Audit compares the first rebound and a later distinct retest-rebound
// on the same predeclared nonoverlapping synthetic trials. Each transition
// consumes only the current timely mark. A missing/late pre-signal mark is
// UNKNOWN, not a skipped bar. Fill happens only at the next slot under
// explicit supplied synthetic permissions; no immediate/same-bar fill.
// Drawdown is the closed-result cumulative sequence in ticks, NOT equity
// mark-to-market. FailedGross means gross <=0 on the frozen holding horizon.
func C195Audit(p C195Plan, trials []C195Trial) (C195Report, error) {
	bad := func() (C195Report, error) { return C195Report{}, errors.New("invalid frozen synthetic C195 audit") }
	n := len(p.TrialStarts)
	if p.Partition != "SYNTHETIC" || !c195SHA(p.DatasetSHA) || !c195SHA(p.SourceSHA) || !c195ID(p.Instrument) || p.PriceUnit != "QUOTE_TICKS_PER_UNIT" || !c195ID(p.RuleVersion) || p.FillConvention != "SYNTHETIC_MARK_FILL_NEXT_SLOT" || !c195Time(p.FrozenAt) || !c195Time(p.Cutoff) || p.FrozenAt >= p.Cutoff || p.Step <= 0 || p.Step > c195MaxTime || p.Level <= 0 || p.Level > c195MaxPrice || p.TouchTolerance < 0 || p.Rebound <= p.TouchTolerance || p.Invalidate < p.TouchTolerance || p.Rebound > c195MaxPrice || p.Invalidate > c195MaxPrice || p.Side != 1 && p.Side != -1 || p.Slots < 4 || p.Slots > c195MaxSlots || p.MaxWait < 2 || p.MaxWait >= p.Slots || p.Hold < 1 || p.Hold >= p.Slots || n < 1 || n > c195MaxTrials || n*p.Slots > 65536 || len(trials) > n {
		return bad()
	}
	for _, x := range []int64{p.Fee, p.Slippage} {
		if x < 0 || x > c195MaxPrice {
			return bad()
		}
	}
	if p.Funding < -c195MaxPrice || p.Funding > c195MaxPrice {
		return bad()
	}
	if p.Step > (c195MaxTime / int64(p.Slots-1)) {
		return bad()
	}
	duration := p.Step * int64(p.Slots-1)
	expected := map[int64]bool{}
	prior := p.FrozenAt
	for _, s := range p.TrialStarts {
		if !c195Time(s) || s <= prior || s > p.Cutoff-duration {
			return bad()
		}
		prior = s + duration
		expected[s] = true
	}
	by := map[int64]C195Trial{}
	for _, t := range trials {
		if !expected[t.Start] || t.DatasetSHA != p.DatasetSHA || t.SourceSHA != p.SourceSHA || t.Instrument != p.Instrument || t.PriceUnit != p.PriceUnit || t.RuleVersion != p.RuleVersion || len(t.Slots) != p.Slots {
			return bad()
		}
		if _, dup := by[t.Start]; dup {
			return bad()
		}
		for i, r := range t.Slots {
			if r.At != t.Start+int64(i)*p.Step || r.MarkKnown && (r.Price <= 0 || r.Price > c195MaxPrice) || !r.MarkKnown && r.Price != 0 || !r.FillKnown && r.FillAllowed {
				return bad()
			}
			if r.MarkKnown || r.FillKnown {
				if !c195Time(r.AvailableAt) || r.AvailableAt < r.At {
					return bad()
				}
			} else if r.AvailableAt != 0 {
				return bad()
			}
		}
		by[t.Start] = t
	}
	out := C195Report{Scope: "SYNTHETIC_FIRST_VS_SECOND_REBOUND_CLOSED_PATH_ONLY", Empirical: "HOLD", EconomicStatus: "SYNTHETIC_CONVENTION_ONLY", SourceRuleStatus: "UNKNOWN_UNVERIFIED_SOURCE", DatasetSHA: p.DatasetSHA, SourceSHA: p.SourceSHA, Instrument: p.Instrument, PriceUnit: p.PriceUnit, RuleVersion: p.RuleVersion}
	firsts, seconds := make([]C195Outcome, 0, n), make([]C195Outcome, 0, n)
	var diff int64
	for _, s := range p.TrialStarts {
		result := C195TrialResult{Start: s, First: C195Outcome{Status: "UNKNOWN"}, Second: C195Outcome{Status: "UNKNOWN"}}
		if t, ok := by[s]; ok {
			a, b := c195Signals(p, t.Slots)
			result.First = c195Outcome(p, t.Slots, a)
			result.Second = c195Outcome(p, t.Slots, b)
		}
		if result.First.NetKnown && result.Second.NetKnown {
			out.PairedKnown++
			diff += result.Second.NetTicks - result.First.NetTicks
		}
		out.Trials = append(out.Trials, result)
		firsts = append(firsts, result.First)
		seconds = append(seconds, result.Second)
	}
	out.First = c195Summary(firsts)
	out.Second = c195Summary(seconds)
	if out.PairedKnown == n {
		out.PairedComplete = true
		out.PairedDifferenceTicks = diff
	}
	return out, nil
}
