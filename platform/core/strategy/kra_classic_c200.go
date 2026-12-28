package strategy

import (
	"errors"
	"strings"
)

const C200MaxTrials = 2048
const C200MaxCost int64 = 1000000000000

type C200Identity struct{ Scope, Dataset, Version, Instrument, ExitSource, SignalSource, CostSource, MoneyUnit, TimeUnit, CostPolicy string }
type C200Slot struct {
	ID                string
	ExitAt, AttemptAt int64
}
type C200Plan struct {
	Identity         C200Identity
	FrozenAt, Cutoff int64
	Slots            []C200Slot
}
type C200ExitReceipt struct {
	Identity                                      C200Identity
	SlotID, ReceiptID, PriorSignalID, PriorOrigin string
	At, AvailableAt                               int64
}
type C200SignalReceipt struct {
	Identity                            C200Identity
	SlotID, ReceiptID, SignalID, Origin string
	At, AvailableAt                     int64
}
type C200CostReceipt struct {
	Identity                                                                 C200Identity
	SlotID, ReceiptID, Status                                                string
	AttemptAt, OutcomeAt, AvailableAt, FeeTicks, SlippageTicks, FundingTicks int64
}
type C200Row struct {
	ID, Gate, CostStatus                             string
	ExitAt, AttemptAt, OutcomeAt, OutcomeAvailableAt int64
	CostKnown, PairedKnown                           bool
	BaselineCost, CandidateCost, AvoidedCost         int64
}
type C200Report struct {
	Plan                                                                                C200Plan
	Expected, Due, NotDue, Allowed, Blocked, Unknown, CostKnown, Paired, Failed, NoFill int
	PairedComplete                                                                      bool
	BaselineCost, CandidateCost, AvoidedCost                                            int64
	Rows                                                                                []C200Row
	Status, Economics                                                                   string
	TradingPermitted                                                                    bool
}

func c200id(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && !strings.ContainsAny(s, "\x00\r\n\t")
}

// Synthetic independent re-entry attempt ledger, no execution/position path.
// Exit receipt must be known before a new signal event, signal known at the
// frozen attempt; a repeated previous ID/origin or already-consumed origin
// is blocked. Caller-declared signal receipts/clock identity not authenticated.
// Compare only declared closed/no-fill synthetic baseline cost on same
// opportunities. Funding signed (positive cost, negative credit). Actual
// fills, net return, drawdown and risk remain unknown.
func C200Audit(p C200Plan, exits []C200ExitReceipt, signals []C200SignalReceipt, costs []C200CostReceipt) (C200Report, error) {
	bad := func() (C200Report, error) { return C200Report{}, errors.New("invalid frozen C200 synthetic evidence") }
	id := p.Identity
	if id.Scope != "SYNTHETIC_OFFLINE" || id.MoneyUnit != "QUOTE_TICKS" || id.TimeUnit != "UTC-ms" || id.CostPolicy != "SYNTHETIC_SAME_OPPORTUNITY_COST_V1" || !c200id(id.Dataset) || !c200id(id.Version) || !c200id(id.Instrument) || !c200id(id.ExitSource) || !c200id(id.SignalSource) || !c200id(id.CostSource) || id.ExitSource == id.SignalSource || id.ExitSource == id.CostSource || id.SignalSource == id.CostSource || p.FrozenAt < 0 || p.Cutoff < p.FrozenAt || len(p.Slots) < 1 || len(p.Slots) > C200MaxTrials || len(exits) > 2*C200MaxTrials || len(signals) > 2*C200MaxTrials || len(costs) > 2*C200MaxTrials {
		return bad()
	}
	expected := map[string]C200Slot{}
	prev := p.FrozenAt
	for _, v := range p.Slots {
		if !c200id(v.ID) || v.ExitAt <= prev || v.AttemptAt <= v.ExitAt {
			return bad()
		}
		if _, ok := expected[v.ID]; ok {
			return bad()
		}
		expected[v.ID] = v
		prev = v.AttemptAt
	}
	ex := map[string]C200ExitReceipt{}
	si := map[string]C200SignalReceipt{}
	co := map[string]C200CostReceipt{}
	proof := map[string]string{}
	for _, v := range exits {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		s, ok := expected[v.SlotID]
		if !ok {
			return bad()
		}
		if s.AttemptAt > p.Cutoff || v.AvailableAt > s.AttemptAt {
			continue
		}
		if v.Identity != id || !c200id(v.ReceiptID) || !c200id(v.PriorSignalID) || !c200id(v.PriorOrigin) || v.At != s.ExitAt || v.AvailableAt < v.At || proof[v.ReceiptID] != "" {
			return bad()
		}
		if _, ok := ex[v.SlotID]; ok {
			return bad()
		}
		proof[v.ReceiptID] = "EXIT"
		ex[v.SlotID] = v
	}
	type signalIdentity struct {
		ID, Origin, Receipt string
		At, AvailableAt     int64
	}
	seenSignal, seenOrigin, seenReceipt := map[string]signalIdentity{}, map[string]signalIdentity{}, map[string]signalIdentity{}
	for _, v := range signals {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		s, ok := expected[v.SlotID]
		if !ok {
			return bad()
		}
		if s.AttemptAt > p.Cutoff || v.AvailableAt > s.AttemptAt {
			continue
		}
		if v.Identity != id || !c200id(v.ReceiptID) || !c200id(v.SignalID) || !c200id(v.Origin) || v.At <= 0 || v.AvailableAt < v.At || proof[v.ReceiptID] != "" && proof[v.ReceiptID] != "SIGNAL" {
			return bad()
		}
		if _, ok := si[v.SlotID]; ok {
			return bad()
		}
		k := signalIdentity{v.SignalID, v.Origin, v.ReceiptID, v.At, v.AvailableAt}
		for j, m := range []map[string]signalIdentity{seenSignal, seenOrigin, seenReceipt} {
			key := []string{v.SignalID, v.Origin, v.ReceiptID}[j]
			if old, ok := m[key]; ok && old != k {
				return bad()
			}
			m[key] = k
		}
		proof[v.ReceiptID] = "SIGNAL"
		si[v.SlotID] = v
	}
	for _, v := range costs {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		s, ok := expected[v.SlotID]
		if !ok {
			return bad()
		}
		if s.AttemptAt > p.Cutoff {
			continue
		}
		if v.Identity != id || !c200id(v.ReceiptID) || v.AttemptAt != s.AttemptAt || v.OutcomeAt <= v.AttemptAt || v.AvailableAt < v.OutcomeAt || proof[v.ReceiptID] != "" || v.FeeTicks < 0 || v.FeeTicks > C200MaxCost || v.SlippageTicks < 0 || v.SlippageTicks > C200MaxCost || v.FundingTicks < -C200MaxCost || v.FundingTicks > C200MaxCost {
			return bad()
		}
		if _, ok := co[v.SlotID]; ok {
			return bad()
		}
		switch v.Status {
		case "CLOSED":
		case "NO_FILL", "FAILED", "UNKNOWN":
			if v.FeeTicks != 0 || v.SlippageTicks != 0 || v.FundingTicks != 0 {
				return bad()
			}
		default:
			return bad()
		}
		proof[v.ReceiptID] = "COST"
		co[v.SlotID] = v
	}
	// Cross-check prior exit signal identity if its receipt is in this ledger.
	for _, v := range ex {
		if old, ok := seenSignal[v.PriorSignalID]; ok && (old.Origin != v.PriorOrigin || old.At >= v.At) {
			return bad()
		}
		if old, ok := seenOrigin[v.PriorOrigin]; ok && (old.ID != v.PriorSignalID || old.At >= v.At) {
			return bad()
		}
	}
	out := C200Report{Plan: p, Expected: len(p.Slots), Status: "SYNTHETIC_REENTRY_COST_DIAGNOSTIC", Economics: "NO_ACTUAL_NET_RETURN_DRAWDOWN_OR_EXECUTION"}
	// Do not alias slice from caller.
	out.Plan.Slots = append([]C200Slot(nil), p.Slots...)
	consumed := map[string]bool{}
	var base, candidate int64
	for _, s := range p.Slots {
		r := C200Row{ID: s.ID, ExitAt: s.ExitAt, AttemptAt: s.AttemptAt, Gate: "NOT_DUE", CostStatus: "UNKNOWN"}
		if s.AttemptAt > p.Cutoff {
			out.NotDue++
			out.Rows = append(out.Rows, r)
			continue
		}
		out.Due++
		a, xa := ex[s.ID]
		b, xb := si[s.ID]
		r.Gate = "UNKNOWN_MISSING_EXIT_OR_SIGNAL"
		if xa && xb {
			if b.At <= a.AvailableAt || b.SignalID == a.PriorSignalID || b.Origin == a.PriorOrigin || consumed[b.Origin] {
				r.Gate = "BLOCKED_NO_INDEPENDENT_POST_EXIT_SIGNAL"
				out.Blocked++
			} else {
				r.Gate = "ALLOWED_SYNTHETIC_NEW_SIGNAL"
				out.Allowed++
				consumed[b.Origin] = true
			}
		} else {
			out.Unknown++
		}
		if c, ok := co[s.ID]; ok {
			r.CostStatus = c.Status
			r.OutcomeAt = c.OutcomeAt
			r.OutcomeAvailableAt = c.AvailableAt
			switch c.Status {
			case "CLOSED":
				r.CostKnown = true
				r.BaselineCost = c.FeeTicks + c.SlippageTicks + c.FundingTicks
			case "NO_FILL":
				r.CostKnown = true
				out.NoFill++
			case "FAILED":
				out.Failed++
			}
		}
		if r.CostKnown {
			out.CostKnown++
			if r.Gate != "UNKNOWN_MISSING_EXIT_OR_SIGNAL" {
				r.PairedKnown = true
				out.Paired++
				if r.Gate == "ALLOWED_SYNTHETIC_NEW_SIGNAL" {
					r.CandidateCost = r.BaselineCost
				}
				r.AvoidedCost = r.BaselineCost - r.CandidateCost
				base += r.BaselineCost
				candidate += r.CandidateCost
			}
		}
		out.Rows = append(out.Rows, r)
	}
	if out.Paired == out.Expected {
		out.PairedComplete = true
		out.BaselineCost = base
		out.CandidateCost = candidate
		out.AvoidedCost = base - candidate
	}
	return out, nil
}
