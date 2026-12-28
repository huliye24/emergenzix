package strategy

import (
	"fmt"
	"strings"
)

const c297MaxRows = 100000
const c297MaxMinor int64 = 1000000000000

// C297Amounts is an offline, non-overlapping cash ledger in integer minor
// units. TotalPay means receipts, AssessmentFee means enrollment/evaluation
// cost, and FailureCost means additional failure cost not already in the fee.
// No exchange conversion, account operations or trading is performed.
type C297Amounts struct {
	TotalPay, AssessmentFee, FailureCost int64
}
type C297Outcome struct {
	// Known=false requires a zero payload. A known inactive outcome is distinct
	// from a missing outcome and has no costs, receipts or failure.
	Known, Active, Failed bool
	Amounts               C297Amounts
	Unit                  string
	AvailableAt           int64 // caller UTC Unix milliseconds
}
type C297Row struct {
	ID                   string
	DecisionAt, ClosedAt int64
	Assumption, Evidence C297Outcome
}
type C297Config struct {
	DatasetVersion, Partition, Unit string
	Cutoff                          int64
}

// C297Metrics is observed-only additive cash arithmetic, not realized
// profitability: missing rows are explicitly counted, not treated as zero.
// MaxDrawdown and LeftTail are on the observed sequence only.
type C297Metrics struct {
	Expected, Valid, Unknown, Active, Inactive, Failed, Losses       int
	TotalPay, AssessmentFee, FailureCost, Net, MaxDrawdown, LeftTail int64
	Known, Complete                                                  bool
}
type C297Report struct {
	DatasetVersion, Partition, Unit                          string
	Cutoff                                                   int64
	Assumptions, Evidence, PairedAssumptions, PairedEvidence C297Metrics
	PairedValid, PairedUnknown                               int
	PairedNetDifference                                      int64 // Evidence minus Assumptions, matched known rows only.
	DifferenceKnown, DifferenceComplete                      bool
	// Synthetic or caller-provided offline fixture evidence is not authenticated.
	Scope string
}

func c297ID(s string) bool { return s != "" && len(s) <= 128 && strings.TrimSpace(s) == s }
func c297ValidateOutcome(o C297Outcome, earliest, latest int64, unit string) bool {
	if !o.Known {
		return o == (C297Outcome{})
	}
	if o.Unit != unit || o.AvailableAt < earliest || o.AvailableAt > latest {
		return false
	}
	if !o.Active {
		return !o.Failed && o.Amounts == (C297Amounts{})
	}
	if !o.Failed && o.Amounts.FailureCost != 0 {
		return false
	}
	for _, v := range []int64{o.Amounts.TotalPay, o.Amounts.AssessmentFee, o.Amounts.FailureCost} {
		if v < 0 || v > c297MaxMinor {
			return false
		}
	}
	return true
}

type c297Accumulator struct {
	metrics C297Metrics
	peak    int64
}

func (a *c297Accumulator) add(o C297Outcome) {
	if !o.Known {
		return
	}
	m := &a.metrics
	m.Valid++
	if o.Active {
		m.Active++
	} else {
		m.Inactive++
	}
	if o.Failed {
		m.Failed++
	}
	v := o.Amounts
	// Per-item bounds and c297MaxRows bound all aggregates and drawdowns.
	net := v.TotalPay - v.AssessmentFee - v.FailureCost
	m.TotalPay += v.TotalPay
	m.AssessmentFee += v.AssessmentFee
	m.FailureCost += v.FailureCost
	m.Net += net
	if net < 0 {
		m.Losses++
	}
	if m.Valid == 1 || net < m.LeftTail {
		m.LeftTail = net
	}
	if m.Net > a.peak {
		a.peak = m.Net
	}
	if dd := a.peak - m.Net; dd > m.MaxDrawdown {
		m.MaxDrawdown = dd
	}
}
func (a c297Accumulator) finish(n int) C297Metrics {
	m := a.metrics
	m.Expected = n
	m.Unknown = n - m.Valid
	m.Known = m.Valid > 0
	m.Complete = m.Valid == n
	return m
}

// C297AssessmentLedger compares frozen synthetic assumptions and caller-supplied
// offline evidence on the same declared opportunities. The unit is a single
// explicit label for integer minor units; no FX or floating point values enter.
// Opportunities cannot overlap. Assumptions must be available by decision time;
// failure-only cost requires Failed=true. Evidence is available only
// at or after close and by cutoff.
// No inference about a real assessment provider, real payouts, alpha or
// execution performance is supported; source and registry gates are external.
func C297AssessmentLedger(cfg C297Config, rows []C297Row) (C297Report, error) {
	fail := func() (C297Report, error) { return C297Report{}, fmt.Errorf("invalid C297 frozen ledger input") }
	if !c297ID(cfg.DatasetVersion) || !c297ID(cfg.Unit) || (cfg.Partition != "SYNTHETIC" && cfg.Partition != "OFFLINE_DEVELOPMENT") || cfg.Cutoff <= 0 || len(rows) == 0 || len(rows) > c297MaxRows {
		return fail()
	}
	ids := make(map[string]bool, len(rows))
	var last int64
	var assumed, evidence, pa, pe c297Accumulator
	for _, r := range rows {
		if !c297ID(r.ID) || ids[r.ID] || r.DecisionAt <= 0 || r.DecisionAt < last || r.ClosedAt <= last || r.ClosedAt < r.DecisionAt || r.ClosedAt > cfg.Cutoff || !c297ValidateOutcome(r.Assumption, 1, r.DecisionAt, cfg.Unit) || !c297ValidateOutcome(r.Evidence, r.ClosedAt, cfg.Cutoff, cfg.Unit) {
			return fail()
		}
		ids[r.ID] = true
		last = r.ClosedAt
		assumed.add(r.Assumption)
		evidence.add(r.Evidence)
		if r.Assumption.Known && r.Evidence.Known {
			pa.add(r.Assumption)
			pe.add(r.Evidence)
		}
	}
	n := len(rows)
	out := C297Report{DatasetVersion: cfg.DatasetVersion, Partition: cfg.Partition, Unit: cfg.Unit, Cutoff: cfg.Cutoff, Assumptions: assumed.finish(n), Evidence: evidence.finish(n), PairedAssumptions: pa.finish(n), PairedEvidence: pe.finish(n), Scope: "OBSERVED_FIXTURE_CASH_ARITHMETIC_NOT_VERIFIED_PAYOUTS"}
	out.PairedValid = out.PairedEvidence.Valid
	out.PairedUnknown = n - out.PairedValid
	out.DifferenceKnown = out.PairedValid > 0
	out.DifferenceComplete = out.PairedValid == n
	if out.DifferenceKnown {
		out.PairedNetDifference = out.PairedEvidence.Net - out.PairedAssumptions.Net
	}
	return out, nil
}
