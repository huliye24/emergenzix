package strategy

import (
	"fmt"
	"strings"
)

const C177MaxReviews = 4096
const C177MaxAtoms int64 = 1_000_000_000_000
const C177DayMillis int64 = 86400000

type C177Identity struct{ Scope, Dataset, Version, Instrument, Venue, Source, NetUnit, CostPolicy, PositionID string }
type C177Plan struct {
	Identity                                                              C177Identity
	FrozenAt, EntryAt, SessionEnd, OriginalDeadline, Cutoff, MaxLossAtoms int64
	RuleID, RuleVersion                                                   string
	ExpectedTimes                                                         []int64
}
type C177Observation struct {
	Identity                                          C177Identity
	At, AvailableAt                                   int64  // actual observation receipt can reach audit after event
	PositionState                                     string // OPEN/CLOSED/UNKNOWN; observed only
	LossEventAt, LossAvailableAt                      int64  // mark and cost receipt must be known no later than review
	LossKnown                                         bool
	GrossAtoms, FeeAtoms, FundingAtoms, SlippageAtoms int64
	ProposalKnown                                     bool // true means observed proposed changes; not permission
	ProposedDeadline, ProposedMaxLossAtoms            int64
	ProposedRuleID, ProposedRuleVersion               string
}
type C177Row struct {
	At, ObservationAvailableAt                                                 int64
	Status, LossStatus, ProposalStatus, ExitEvidence, ProposedDeadlineEvidence string
	NetAtoms                                                                   int64
	NetKnown                                                                   bool
}
type C177Report struct {
	Identity                                                                                                                                                                                         C177Identity
	FrozenAt, OriginalDeadline, MaxLossAtoms, Cutoff                                                                                                                                                 int64
	RuleID, RuleVersion                                                                                                                                                                              string
	Expected, Due, Pending, Received, Missing, UnknownPosition, LossKnown, LossUnknown, ObservedProposals, Relaxations, RelaxationsDuringLoss, RelaxationsLossUnknown, RuleReviewHolds, OpenPastExit int
	Rows                                                                                                                                                                                             []C177Row
	EconomicStatus, Execution, SourceStatus, FrozenDeadlineEvidence                                                                                                                                  string
	ActualVerified                                                                                                                                                                                   bool
}

func c177Token(s string) bool { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }

// EvaluateC177 audits frozen synthetic position-contract reviews. Any
// proposed horizon extension or widening of the original loss ceiling is
// recorded as relaxation, independent of profitability. Arbitrary rule
// change remains unverified. No order, recommendation, position mutation,
// realized P&L or approval path exists; the observed exit is evidence only.
func EvaluateC177(p C177Plan, rows []C177Observation) (C177Report, error) {
	var z C177Report
	id := p.Identity
	if id.Scope != "SYNTHETIC_HOLDOUT" || id.NetUnit != "INTEGER_NET_ATOMS" || !c177Token(id.Dataset) || !c177Token(id.Version) || !c177Token(id.Instrument) || !c177Token(id.Venue) || !c177Token(id.Source) || !c177Token(id.CostPolicy) || !c177Token(id.PositionID) || !c177Token(p.RuleID) || !c177Token(p.RuleVersion) || p.FrozenAt < 1 || p.EntryAt < p.FrozenAt || p.SessionEnd <= p.EntryAt || p.SessionEnd-p.EntryAt > C177DayMillis || p.OriginalDeadline <= p.EntryAt || p.OriginalDeadline > p.SessionEnd || p.Cutoff < p.FrozenAt || p.MaxLossAtoms <= 0 || p.MaxLossAtoms > C177MaxAtoms || len(p.ExpectedTimes) == 0 || len(p.ExpectedTimes) > C177MaxReviews || len(rows) > C177MaxReviews {
		return z, fmt.Errorf("invalid frozen C177 contract")
	}
	expected := map[int64]bool{}
	prev := int64(0)
	for _, at := range p.ExpectedTimes {
		if at < p.EntryAt || at <= prev {
			return z, fmt.Errorf("invalid review roster")
		}
		prev = at
		expected[at] = true
	}
	by := map[int64]C177Observation{}
	for _, v := range rows {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		if v.Identity != id || !expected[v.At] || v.At > p.Cutoff || v.AvailableAt < v.At {
			return z, fmt.Errorf("invalid visible review identity/time")
		}
		if _, ok := by[v.At]; ok {
			return z, fmt.Errorf("duplicate visible review")
		}
		by[v.At] = v
	}
	r := C177Report{Identity: id, FrozenAt: p.FrozenAt, OriginalDeadline: p.OriginalDeadline, MaxLossAtoms: p.MaxLossAtoms, Cutoff: p.Cutoff, RuleID: p.RuleID, RuleVersion: p.RuleVersion, Expected: len(p.ExpectedTimes), EconomicStatus: "UNKNOWN_NO_REALIZED_OUTCOME", Execution: "NO_EXECUTION_OR_AUTHORITY", SourceStatus: "UNVERIFIED_CALLER_SYNTHETIC"}
	closed := false
	for _, at := range p.ExpectedTimes {
		q := C177Row{At: at, Status: "MISSING", LossStatus: "UNKNOWN", ProposalStatus: "UNKNOWN", ExitEvidence: "UNKNOWN"}
		if at > p.Cutoff {
			q.Status = "NOT_DUE"
			r.Pending++
			r.Rows = append(r.Rows, q)
			continue
		}
		r.Due++
		v, ok := by[at]
		if !ok {
			r.Missing++
			r.Rows = append(r.Rows, q)
			continue
		}
		r.Received++
		q.ObservationAvailableAt = v.AvailableAt
		q.Status = v.PositionState
		if v.PositionState != "OPEN" && v.PositionState != "CLOSED" && v.PositionState != "UNKNOWN" {
			return z, fmt.Errorf("invalid position evidence")
		}
		if v.PositionState == "OPEN" && closed {
			return z, fmt.Errorf("same frozen position reopens after recorded closure")
		}
		if v.PositionState == "CLOSED" {
			closed = true
			q.ExitEvidence = "OBSERVED_CLOSED"
		}
		if v.PositionState == "UNKNOWN" {
			r.UnknownPosition++
		}
		// Missing or post-decision mark/cost receipt cannot establish loss.
		if v.LossKnown && v.LossEventAt == at && v.LossEventAt >= p.EntryAt && v.LossAvailableAt >= v.LossEventAt && v.LossAvailableAt <= at {
			if v.GrossAtoms < -C177MaxAtoms || v.GrossAtoms > C177MaxAtoms || v.FeeAtoms < 0 || v.FeeAtoms > C177MaxAtoms || v.FundingAtoms < -C177MaxAtoms || v.FundingAtoms > C177MaxAtoms || v.SlippageAtoms < 0 || v.SlippageAtoms > C177MaxAtoms {
				return z, fmt.Errorf("invalid visible loss input")
			}
			q.NetKnown = true
			q.NetAtoms = v.GrossAtoms - v.FeeAtoms - v.FundingAtoms - v.SlippageAtoms
			q.LossStatus = "NONLOSS"
			if q.NetAtoms < 0 {
				q.LossStatus = "LOSS"
			}
			r.LossKnown++
		} else {
			if !v.LossKnown && v.LossAvailableAt <= at && (v.LossEventAt != 0 || v.LossAvailableAt != 0 || v.GrossAtoms != 0 || v.FeeAtoms != 0 || v.FundingAtoms != 0 || v.SlippageAtoms != 0) {
				return z, fmt.Errorf("missing mark carries visible payload")
			}
			if v.LossKnown && (v.LossAvailableAt < 0 || v.LossEventAt < 0) {
				return z, fmt.Errorf("invalid mark availability")
			}
			r.LossUnknown++
		}
		if v.PositionState == "OPEN" {
			if at >= p.OriginalDeadline || q.NetKnown && q.NetAtoms <= -p.MaxLossAtoms {
				q.ExitEvidence = "OBSERVED_OPEN_PAST_FROZEN_EXIT"
				r.OpenPastExit++
			} else if q.NetKnown {
				q.ExitEvidence = "NO_OBSERVED_BREACH_AT_REVIEW"
			}
		}
		if v.ProposalKnown {
			if !c177Token(v.ProposedRuleID) || !c177Token(v.ProposedRuleVersion) || v.ProposedDeadline < p.EntryAt || v.ProposedMaxLossAtoms <= 0 || v.ProposedMaxLossAtoms > C177MaxAtoms {
				return z, fmt.Errorf("invalid proposal evidence")
			}
			r.ObservedProposals++
			if v.ProposedDeadline > p.OriginalDeadline || v.ProposedMaxLossAtoms > p.MaxLossAtoms {
				q.ProposalStatus = "RELAXATION_OBSERVED"
				r.Relaxations++
				if q.LossStatus == "LOSS" {
					r.RelaxationsDuringLoss++
				} else if !q.NetKnown {
					r.RelaxationsLossUnknown++
				}
			} else if v.ProposedRuleID != p.RuleID || v.ProposedRuleVersion != p.RuleVersion {
				q.ProposalStatus = "UNKNOWN_RULE_CHANGE"
				r.RuleReviewHolds++
			} else {
				q.ProposalStatus = "NO_RELAXATION_OBSERVED"
			}
		} else {
			if v.ProposedDeadline != 0 || v.ProposedMaxLossAtoms != 0 || v.ProposedRuleID != "" || v.ProposedRuleVersion != "" {
				return z, fmt.Errorf("unknown proposal carries payload")
			}
		}
		r.Rows = append(r.Rows, q)
	}
	// Coverage at each declared deadline is a separate retrospective
	// observation, not evidence that a proposed rule was enacted.
	deadlineEvidence := func(deadline int64) string {
		if deadline > p.Cutoff {
			return "UNKNOWN_NOT_DUE"
		}
		d, ok := by[deadline]
		if !ok || d.PositionState == "UNKNOWN" {
			return "UNKNOWN_MISSING_REVIEW"
		}
		if d.PositionState == "CLOSED" {
			return "OBSERVED_CLOSED_AT_DEADLINE"
		}
		return "OBSERVED_OPEN_AT_DEADLINE"
	}
	r.FrozenDeadlineEvidence = deadlineEvidence(p.OriginalDeadline)
	for i := range r.Rows {
		step := &r.Rows[i]
		if v, ok := by[step.At]; ok && v.ProposalKnown {
			if v.ProposedDeadline < step.At {
				step.ProposedDeadlineEvidence = "UNKNOWN_RETROACTIVE_PROPOSAL"
			} else {
				step.ProposedDeadlineEvidence = deadlineEvidence(v.ProposedDeadline)
			}
		} else {
			step.ProposedDeadlineEvidence = "UNKNOWN_NO_PROPOSAL"
		}
	}
	return r, nil
}
