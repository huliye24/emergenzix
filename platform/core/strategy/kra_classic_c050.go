package strategy

import (
	"fmt"
	"strings"
	"time"
)

// Legacy ordinal boolean event detector, not a price or PIT signal.
type T900x364KRAClassicC050 struct {
	window              time.Duration
	lastJump, lastEvent time.Time
	hasJump             bool
}

func T900x364NewKRAClassicC050(window time.Duration) *T900x364KRAClassicC050 {
	return &T900x364KRAClassicC050{window: window}
}
func (d *T900x364KRAClassicC050) Process(t time.Time, isJump, isReversal bool) (reversed, seen bool) {
	if d == nil || d.window <= 0 || t.IsZero() || (!d.lastEvent.IsZero() && !t.After(d.lastEvent)) || isJump && isReversal {
		return false, false
	}
	d.lastEvent = t
	if isJump {
		d.lastJump = t
		d.hasJump = true
	}
	if isReversal {
		seen = true
		reversed = d.hasJump && t.After(d.lastJump) && !t.After(d.lastJump.Add(d.window))
		d.hasJump = false
	}
	return
}

const c050MaxSlots = 4096
const c050MaxCandidates = 512
const c050MaxPrice int64 = 1000000000000
const c050MaxBP int64 = 1000000
const c050MaxCost int64 = 1000000000
const c050MaxTime int64 = 253402300799999

type C050Identity struct{ Scope, DatasetVersion, Source, Venue, Instrument, PriceUnit string }
type C050Plan struct {
	CostUnit                                       string // quote atoms per exactly one hypothetical base unit
	Identity                                       C050Identity
	FrozenAt, Start, StepMS, DecisionLagMS, Cutoff int64
	ExpectedSlots, Horizon                         int
	CandidateIndices                               []int // predeclared jump slots, disjoint pre/post windows
	JumpThresholdBP, OutcomeThresholdBP            int64
	FeeAtoms, SlippageAtoms, FundingCostAtoms      int64 // symmetric adverse hypothetical quote atoms per one base unit
}
type C050Price struct {
	Identity                    C050Identity
	EventAt, AvailableAt, Price int64
	Known                       bool
}
type C050Event struct {
	TriggerKnownAt, OutcomeKnownAt                                                                                    int64
	CandidateIndex                                                                                                    int
	JumpAt, DecisionAt, EntryMarkAt, EndAt                                                                            int64
	Status                                                                                                            string
	JumpKnown, Triggered, OutcomeKnown, MarkDiagnosticKnown                                                           bool
	JumpSign                                                                                                          int
	JumpNumerator, JumpDenominator, EndpointSignedMove, EndpointBase                                                  int64
	ExpectedPost, ObservedPost, MissingPost, LatePost, NotDuePost                                                     int
	ContinuationGross, ReversalGross, ContinuationNet, ReversalNet, ContinuationDrawdown, ReversalDrawdown, CostAtoms int64
}
type C050Report struct {
	CostUnit                                                                                                                                            string
	Identity                                                                                                                                            C050Identity
	Scope, Status, EconomicStatus                                                                                                                       string
	ExpectedCandidates, KnownTriggers, NoJump, Triggered, UnknownTrigger, NotDueTrigger, UnknownPost, Continuation, Reversal, Neither, KnownNonReversal int
	MatchedMarkPaths, ContinuationNegative, ReversalNegative                                                                                            int
	ContinuationNetSum, ReversalNetSum, ContinuationWorst, ReversalWorst                                                                                int64
	WorstKnown, ActualVerified                                                                                                                          bool
	Events                                                                                                                                              []C050Event
}

func c050ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}
func c050Time(t int64) bool { return t > 0 && t <= c050MaxTime }
func c050Abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
func c050Cost(x int64) bool { return x >= 0 && x <= c050MaxCost }

// C050JumpStudy is a frozen nonoverlapping synthetic event study. Jump is
// close-to-close change at the predeclared slot, and both trigger prices must
// be available by its fixed decision before the next slot. Evaluation begins
// at the NEXT price mark and ends at fixed horizon. Endpoint continuation,
// reversal and neither are mutually exclusive. Complete path marks provide
// symmetric adverse-cost hypothetical mark-to-mark diagnostics only; no fills,
// returns on capital or tradeable lead are inferred.
func C050JumpStudy(p C050Plan, rows []C050Price) (C050Report, error) {
	fail := func() (C050Report, error) {
		return C050Report{Status: "INVALID"}, fmt.Errorf("invalid C050 frozen synthetic jump study")
	}
	id := p.Identity
	for _, v := range []string{id.DatasetVersion, id.Source, id.Venue, id.Instrument} {
		if !c050ID(v) {
			return fail()
		}
	}
	if id.Scope != "SYNTHETIC_OFFLINE" || id.PriceUnit != "QUOTE_ATOMS_PER_BASE_UNIT" || p.CostUnit != "QUOTE_ATOMS_PER_ONE_BASE_UNIT" || !c050Time(p.FrozenAt) || !c050Time(p.Start) || !c050Time(p.Cutoff) || p.FrozenAt >= p.Start || p.Cutoff < p.FrozenAt || p.StepMS <= 0 || p.DecisionLagMS < 0 || p.DecisionLagMS >= p.StepMS || p.ExpectedSlots < 4 || p.ExpectedSlots > c050MaxSlots || int64(p.ExpectedSlots-1) > (c050MaxTime-p.Start)/p.StepMS || p.Horizon < 2 || p.Horizon >= p.ExpectedSlots || len(rows) > p.ExpectedSlots || len(p.CandidateIndices) == 0 || len(p.CandidateIndices) > c050MaxCandidates || p.JumpThresholdBP <= 0 || p.JumpThresholdBP > c050MaxBP || p.OutcomeThresholdBP <= 0 || p.OutcomeThresholdBP > c050MaxBP || !c050Cost(p.FeeAtoms) || !c050Cost(p.SlippageAtoms) || !c050Cost(p.FundingCostAtoms) {
		return fail()
	}
	last := p.Start + int64(p.ExpectedSlots-1)*p.StepMS
	if p.DecisionLagMS > c050MaxTime-last {
		return fail()
	}
	prevEnd := -1
	for _, i := range p.CandidateIndices {
		if i < 1 || i > p.ExpectedSlots-1-p.Horizon || i-1 <= prevEnd {
			return fail()
		}
		prevEnd = i + p.Horizon
	}
	by := map[int64]C050Price{}
	prev := int64(0)
	for _, x := range rows {
		if x.Identity != id || x.EventAt < p.Start || x.EventAt > last || (x.EventAt-p.Start)%p.StepMS != 0 || x.EventAt <= prev {
			return fail()
		}
		prev = x.EventAt
		if !x.Known {
			if x.AvailableAt != 0 || x.Price != 0 {
				return fail()
			}
		} else if !c050Time(x.AvailableAt) || x.AvailableAt < x.EventAt || x.AvailableAt <= p.Cutoff && (x.Price <= 0 || x.Price > c050MaxPrice) {
			return fail()
		}
		// Future unseen rows are absent as of cutoff. Physical transport
		// cannot distinguish a missing mark from a not-yet-arrived mark.
		if x.Known && x.AvailableAt <= p.Cutoff {
			by[x.EventAt] = x
		}
	}
	r := C050Report{Identity: id, CostUnit: p.CostUnit, Scope: "SYNTHETIC_JUMP_ENDPOINT_AND_MARK_COMPARISON", Status: "UNKNOWN_INCOMPLETE_CANDIDATES", EconomicStatus: "HYPOTHETICAL_UNIT_MARK_DIAGNOSTIC_NOT_EXECUTION", ExpectedCandidates: len(p.CandidateIndices)}
	cost := p.FeeAtoms + p.SlippageAtoms + p.FundingCostAtoms
	for _, i := range p.CandidateIndices {
		t := p.Start + int64(i)*p.StepMS
		dec := t + p.DecisionLagMS
		entry := t + p.StepMS
		end := t + int64(p.Horizon)*p.StepMS
		z := C050Event{CandidateIndex: i, JumpAt: t, DecisionAt: dec, EntryMarkAt: entry, EndAt: end, Status: "UNKNOWN_TRIGGER"}
		if dec > p.Cutoff {
			r.UnknownTrigger++
			r.NotDueTrigger++
			z.Status = "UNKNOWN_TRIGGER_NOT_DUE"
			r.Events = append(r.Events, z)
			continue
		}
		a, ao := by[t-p.StepMS]
		b, bo := by[t]
		if !ao || !bo || !a.Known || !b.Known || a.AvailableAt > dec || b.AvailableAt > dec {
			r.UnknownTrigger++
			r.Events = append(r.Events, z)
			continue
		}
		z.JumpKnown = true
		z.TriggerKnownAt = a.AvailableAt
		if b.AvailableAt > z.TriggerKnownAt {
			z.TriggerKnownAt = b.AvailableAt
		}
		r.KnownTriggers++
		delta := b.Price - a.Price
		z.JumpNumerator = delta
		z.JumpDenominator = a.Price
		if c050Abs(delta)*10000 < a.Price*p.JumpThresholdBP {
			z.Status = "NO_JUMP"
			r.NoJump++
			r.Events = append(r.Events, z)
			continue
		}
		z.Triggered = true
		r.Triggered++
		z.JumpSign = 1
		if delta < 0 {
			z.JumpSign = -1
		}
		z.ExpectedPost = p.Horizon
		vals := make([]int64, 0, p.Horizon)
		outcomeAt := z.TriggerKnownAt
		for j := 1; j <= p.Horizon; j++ {
			at := t + int64(j)*p.StepMS
			if at > p.Cutoff {
				z.NotDuePost++
				continue
			}
			x, ok := by[at]
			if !ok || !x.Known {
				z.MissingPost++
				continue
			}
			if j == 1 && x.AvailableAt > at {
				z.LatePost++
				continue
			}
			z.ObservedPost++
			vals = append(vals, x.Price)
			if x.AvailableAt > outcomeAt {
				outcomeAt = x.AvailableAt
			}
		}
		if z.ObservedPost != z.ExpectedPost {
			z.Status = "UNKNOWN_POST_WINDOW"
			r.UnknownPost++
			r.Events = append(r.Events, z)
			continue
		}
		z.OutcomeKnown = true
		z.OutcomeKnownAt = outcomeAt
		z.MarkDiagnosticKnown = true
		z.EndpointBase = vals[0]
		move := int64(z.JumpSign) * (vals[len(vals)-1] - vals[0])
		z.EndpointSignedMove = move
		switch {
		case move*10000 >= z.EndpointBase*p.OutcomeThresholdBP:
			z.Status = "CONTINUATION"
			r.Continuation++
			r.KnownNonReversal++
		case move*10000 <= -z.EndpointBase*p.OutcomeThresholdBP:
			z.Status = "REVERSAL"
			r.Reversal++
		default:
			z.Status = "NEITHER_NO_REVERSAL"
			r.Neither++
			r.KnownNonReversal++
		}
		z.CostAtoms = cost
		z.ContinuationGross = move
		z.ReversalGross = -move
		z.ContinuationNet = move - cost
		z.ReversalNet = -move - cost
		var cPeak, vPeak int64
		for _, x := range vals {
			v := int64(z.JumpSign) * (x - vals[0])
			cn, vn := v-cost, -v-cost
			if cn > cPeak {
				cPeak = cn
			}
			if vn > vPeak {
				vPeak = vn
			}
			if cPeak-cn > z.ContinuationDrawdown {
				z.ContinuationDrawdown = cPeak - cn
			}
			if vPeak-vn > z.ReversalDrawdown {
				z.ReversalDrawdown = vPeak - vn
			}
		}
		r.MatchedMarkPaths++
		r.ContinuationNetSum += z.ContinuationNet
		r.ReversalNetSum += z.ReversalNet
		if z.ContinuationNet < 0 {
			r.ContinuationNegative++
		}
		if z.ReversalNet < 0 {
			r.ReversalNegative++
		}
		if !r.WorstKnown || z.ContinuationNet < r.ContinuationWorst {
			r.ContinuationWorst = z.ContinuationNet
		}
		if !r.WorstKnown || z.ReversalNet < r.ReversalWorst {
			r.ReversalWorst = z.ReversalNet
		}
		r.WorstKnown = true
		r.Events = append(r.Events, z)
	}
	if r.UnknownTrigger+r.UnknownPost == 0 {
		r.Status = "COMPLETE_SYNTHETIC_CANDIDATES"
	}
	return r, nil
}
