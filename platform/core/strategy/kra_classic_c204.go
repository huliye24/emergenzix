package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	C204MaxCases       = 512
	C204MaxSlots       = 8192
	c204MaxTicks int64 = 1000000000
	c204MaxQty   int64 = 1000000
)

// This is a synthetic ablation of an explicitly caller-declared fixed entry
// candidate, not a reconstruction of a named trader's method. The caller
// must freeze entries, split/manifest, horizon, review and cost/risk rules
// without seeing the evaluation quotes. No signal, order, fill, or market
// return is produced. Units are price ticks * quantity atoms, not currency.
type C204Case struct {
	ID, Side string // LONG, SHORT, or FLAT (caller declared no entry).
	EntryAt  int64  // Unix milliseconds, strictly after freeze.
}
type C204Plan struct {
	Scope, Dataset, Version, ManifestSHA, Instrument, Venue, Source, CostPolicy, Unit string
	FrozenAt, Cutoff, StepMillis, HorizonSteps, QuickReviewStep                       int64
	Quantity, StopLossPerUnit, QuickMinNetPerUnit, RiskBudgetAtoms                    int64
	FeePerUnit, FundingDebitPerUnit, SlippagePerUnit                                  int64 // declared round-trip debits
	Cases                                                                             []C204Case
}
type C204Quote struct {
	PlanSHA, CaseID                    string
	EventAt, AvailableAt               int64
	BidTicks, AskTicks, BidQty, AskQty int64
	Known                              bool
}
type C204Arm struct {
	Name, Status                               string
	Known, NoTrade, RiskBreach, QuickTriggered bool
	ExitAt, NetAtoms                           int64 // terminal only when Known
	// The mark diagnostics are witnessed through the contiguous timely,
	// full-size prefix, including for UNKNOWN/PENDING terminal paths.
	// With zero ObservedMarks their zero value has no evidentiary meaning.
	ObservedMarks, MaxMarkDrawdownAtoms, WorstMarkAtoms int64
}
type C204Row struct {
	ID, Side                            string
	EntryAt                             int64
	Hold, FixedStop, QuickAndStop, Flat C204Arm
	PairedKnown                         bool
	IncrementalQuickAtoms               int64 // quick+stop minus same fixed-stop baseline
}
type C204Summary struct {
	Expected, Known, Unknown, Pending, NoTrade, RiskBreaches, Negative int
	// RiskBreaches counts witnessed prefix breaches, including unresolved arms.
	// RiskObserved counts arms with at least one timely full-size mark.
	RiskObserved int
	// Metrics describe the ALL-ARM complete paired case subset only.
	Paired, PairedNegative, PairedRiskBreaches                                            int
	PairedNetAtoms, PairedWorstCaseAtoms, PairedP05Atoms, PairedCaseSequenceDrawdownAtoms int64
	PairedMetricsKnown                                                                    bool
}
type C204Report struct {
	PlanSHA, Source, Scope, Execution, Economics string
	Cutoff                                       int64
	Expected, PairedKnown, Unresolved            int
	AllExpectedKnown, ActualVerified             bool
	Hold, FixedStop, QuickAndStop, Flat          C204Summary
	PairedQuickMinusStopAtoms                    int64
	Rows                                         []C204Row
}

func c204String(s string) bool {
	if len(s) == 0 || len(s) > 128 || !utf8.ValidString(s) || strings.TrimSpace(s) != s {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}
func c204SHA(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, err := hex.DecodeString(s)
	return err == nil && hex.EncodeToString(b) == s
}
func C204PlanSHA(p C204Plan) string {
	if p.Scope != "SYNTHETIC_HOLDOUT" || p.Unit != "PRICE_TICKS_QUANTITY_ATOMS" || !c204SHA(p.ManifestSHA) ||
		p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.StepMillis < 1 || p.StepMillis > c204MaxTicks ||
		p.HorizonSteps < 2 || p.HorizonSteps >= C204MaxSlots || p.QuickReviewStep < 1 || p.QuickReviewStep >= p.HorizonSteps ||
		p.Quantity < 1 || p.Quantity > c204MaxQty || p.StopLossPerUnit < 1 || p.StopLossPerUnit > c204MaxTicks ||
		p.QuickMinNetPerUnit < 0 || p.QuickMinNetPerUnit > c204MaxTicks ||
		p.RiskBudgetAtoms < 1 || p.RiskBudgetAtoms > 4*c204MaxTicks*c204MaxQty ||
		p.RiskBudgetAtoms < p.StopLossPerUnit*p.Quantity ||
		len(p.Cases) < 1 || len(p.Cases) > C204MaxCases ||
		int64(len(p.Cases))*(p.HorizonSteps+1) > C204MaxSlots {
		return ""
	}
	for _, x := range []int64{p.FeePerUnit, p.FundingDebitPerUnit, p.SlippagePerUnit} {
		if x < 0 || x > c204MaxTicks {
			return ""
		}
	}
	for _, x := range []string{p.Dataset, p.Version, p.Instrument, p.Venue, p.Source, p.CostPolicy} {
		if !c204String(x) {
			return ""
		}
	}
	seen := map[string]bool{}
	prevEnd := p.FrozenAt
	for _, c := range p.Cases {
		if !c204String(c.ID) || seen[c.ID] || c.EntryAt <= prevEnd ||
			c.EntryAt > math.MaxInt64-p.HorizonSteps*p.StepMillis ||
			(c.Side != "LONG" && c.Side != "SHORT" && c.Side != "FLAT") {
			return ""
		}
		seen[c.ID] = true
		prevEnd = c.EntryAt + p.HorizonSteps*p.StepMillis
	}
	p.Cutoff = 0 // identity is stable across monotonic as-of snapshots.
	encoded, err := json.Marshal(p)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(encoded)
	return hex.EncodeToString(h[:])
}

type c204Key struct {
	id string
	at int64
}

const (
	c204Complete  = "SYNTHETIC_TERMINAL_MARK"
	c204NoTrade   = "SYNTHETIC_NO_ENTRY"
	c204Missing   = "UNKNOWN_MISSING_OR_LATE_QUOTE"
	c204Liquidity = "UNKNOWN_INSUFFICIENT_EXIT_QUANTITY"
	c204Pending   = "PENDING"
)

func c204Arm(name, status string, known, noTrade bool) C204Arm {
	return C204Arm{Name: name, Status: status, Known: known, NoTrade: noTrade}
}
func C204Evaluate(p C204Plan, quotes []C204Quote) (C204Report, error) {
	var zero C204Report
	h := C204PlanSHA(p)
	if h == "" || len(quotes) > C204MaxSlots {
		return zero, fmt.Errorf("invalid C204 protocol")
	}
	cases := map[string]C204Case{}
	for _, c := range p.Cases {
		cases[c.ID] = c
	}
	available := map[c204Key]C204Quote{}
	// Ignore future payloads before validation: they cannot affect an as-of
	// report. Visible but late snapshots cannot replace a timely observation.
	for _, q := range quotes {
		if q.AvailableAt > p.Cutoff || (!q.Known && q.AvailableAt == 0 && q.EventAt > p.Cutoff) {
			continue
		}
		if !c204String(q.CaseID) {
			return zero, fmt.Errorf("invalid quote identity")
		}
		c, ok := cases[q.CaseID]
		if !ok || q.PlanSHA != h || q.EventAt < c.EntryAt || q.EventAt > c.EntryAt+p.HorizonSteps*p.StepMillis ||
			(q.EventAt-c.EntryAt)%p.StepMillis != 0 {
			return zero, fmt.Errorf("foreign or misaligned quote")
		}
		if q.Known {
			if q.AvailableAt < q.EventAt || q.BidTicks < 1 || q.AskTicks < q.BidTicks || q.AskTicks > c204MaxTicks ||
				q.BidQty < 0 || q.BidQty > c204MaxQty || q.AskQty < 0 || q.AskQty > c204MaxQty {
				return zero, fmt.Errorf("invalid known snapshot")
			}
			if q.AvailableAt != q.EventAt {
				continue
			}
		} else {
			if q.AvailableAt != 0 || q.BidTicks != 0 || q.AskTicks != 0 || q.BidQty != 0 || q.AskQty != 0 {
				return zero, fmt.Errorf("invalid unknown snapshot")
			}
		}
		k := c204Key{q.CaseID, q.EventAt}
		if _, ok := available[k]; ok {
			return zero, fmt.Errorf("duplicate timely snapshot")
		}
		available[k] = q
	}
	result := C204Report{PlanSHA: h, Cutoff: p.Cutoff, Expected: len(p.Cases), Source: "CALLER_SYNTHETIC_UNVERIFIED", Scope: "CONDITIONAL_ABLATION_NOT_NAMED_STRATEGY", Execution: "NO_EXECUTION", Economics: "SYNTHETIC_FULL_SIZE_MARKS_NOT_REALIZED_PNL"}
	costs := p.FeePerUnit + p.FundingDebitPerUnit + p.SlippagePerUnit
	run := func(c C204Case, name string, stop, quick bool) C204Arm {
		if c.EntryAt > p.Cutoff {
			return c204Arm(name, c204Pending, false, false)
		}
		if c.Side == "FLAT" || name == "FLAT" {
			return c204Arm(name, c204NoTrade, true, true)
		}
		ent, eok := available[c204Key{c.ID, c.EntryAt}]
		if !eok || !ent.Known {
			return c204Arm(name, c204Missing, false, false)
		}
		entryPrice, entryQty := ent.AskTicks, ent.AskQty
		if c.Side == "SHORT" {
			entryPrice, entryQty = ent.BidTicks, ent.BidQty
		}
		if entryQty < p.Quantity {
			return c204Arm(name, c204NoTrade, true, true)
		}
		var peak, worst, dd, observed int64
		breached := false
		prefix := func(status string, known bool) C204Arm {
			a := c204Arm(name, status, known, false)
			a.ObservedMarks = observed
			a.WorstMarkAtoms = worst
			a.MaxMarkDrawdownAtoms = dd
			a.RiskBreach = breached
			return a
		}
		for i := int64(0); i <= p.HorizonSteps; i++ {
			at := c.EntryAt + i*p.StepMillis
			if at > p.Cutoff {
				return prefix(c204Pending, false)
			}
			q, ok := available[c204Key{c.ID, at}]
			if !ok || !q.Known {
				return prefix(c204Missing, false)
			}
			exitQty, move := q.BidQty, q.BidTicks-entryPrice
			if c.Side == "SHORT" {
				exitQty, move = q.AskQty, entryPrice-q.AskTicks
			}
			// Full-size executable-side quote is required at every mark.
			// Do not fill missing liquidity or assume partial fills.
			if exitQty < p.Quantity {
				return prefix(c204Liquidity, false)
			}
			perUnit := move - costs
			net := perUnit * p.Quantity
			observed++
			if net > peak {
				peak = net
			}
			if net < worst {
				worst = net
			}
			if peak-net > dd {
				dd = peak - net
			}
			if net < -p.RiskBudgetAtoms {
				breached = true
			}
			stopNow := i > 0 && stop && perUnit <= -p.StopLossPerUnit
			quickNow := quick && !stopNow && i == p.QuickReviewStep && perUnit < p.QuickMinNetPerUnit
			if stopNow || quickNow || i == p.HorizonSteps {
				a := prefix(c204Complete, true)
				a.ExitAt = at
				a.NetAtoms = net
				a.QuickTriggered = quickNow
				return a
			}
		}
		return prefix(c204Pending, false)
	}
	for _, c := range p.Cases {
		row := C204Row{ID: c.ID, Side: c.Side, EntryAt: c.EntryAt}
		row.Hold = run(c, "FIXED_HORIZON", false, false)
		row.FixedStop = run(c, "FIXED_STOP", true, false)
		row.QuickAndStop = run(c, "QUICK_PLUS_SAME_STOP", true, true)
		row.Flat = run(c, "FLAT", false, false)
		row.PairedKnown = row.Hold.Known && row.FixedStop.Known && row.QuickAndStop.Known && row.Flat.Known
		if row.PairedKnown {
			result.PairedKnown++
			row.IncrementalQuickAtoms = row.QuickAndStop.NetAtoms - row.FixedStop.NetAtoms
			result.PairedQuickMinusStopAtoms += row.IncrementalQuickAtoms
		}
		result.Rows = append(result.Rows, row)
	}
	result.Unresolved = result.Expected - result.PairedKnown
	result.AllExpectedKnown = result.Unresolved == 0
	summarize := func(get func(C204Row) C204Arm) C204Summary {
		s := C204Summary{Expected: result.Expected}
		vals := []int64{}
		var running, peak int64
		for _, r := range result.Rows {
			a := get(r)
			if a.ObservedMarks > 0 {
				s.RiskObserved++
			}
			if a.RiskBreach {
				s.RiskBreaches++
			}
			if !a.Known {
				if a.Status == c204Pending {
					s.Pending++
				} else {
					s.Unknown++
				}
			} else {
				s.Known++
				if a.NoTrade {
					s.NoTrade++
				}
				if a.NetAtoms < 0 {
					s.Negative++
				}
			}
			if !r.PairedKnown {
				continue
			}
			vals = append(vals, a.NetAtoms)
			s.Paired++
			if a.NetAtoms < 0 {
				s.PairedNegative++
			}
			if a.RiskBreach {
				s.PairedRiskBreaches++
			}
			running += a.NetAtoms
			if running > peak {
				peak = running
			}
			if peak-running > s.PairedCaseSequenceDrawdownAtoms {
				s.PairedCaseSequenceDrawdownAtoms = peak - running
			}
		}
		if len(vals) > 0 {
			sort.Slice(vals, func(i, j int) bool { return vals[i] < vals[j] })
			s.PairedMetricsKnown = true
			s.PairedNetAtoms = running
			s.PairedWorstCaseAtoms = vals[0]
			s.PairedP05Atoms = vals[(len(vals)+19)/20-1] // nearest rank ceil(5% * n)
		}
		return s
	}
	result.Hold = summarize(func(r C204Row) C204Arm { return r.Hold })
	result.FixedStop = summarize(func(r C204Row) C204Arm { return r.FixedStop })
	result.QuickAndStop = summarize(func(r C204Row) C204Arm { return r.QuickAndStop })
	result.Flat = summarize(func(r C204Row) C204Arm { return r.Flat })
	return result, nil
}
