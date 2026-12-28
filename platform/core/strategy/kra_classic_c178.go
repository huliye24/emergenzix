package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

const C178MaxSlots = 1024
const C178MaxUnits int64 = 1000000
const C178MaxCost int64 = 1000000000000

type C178Slot struct {
	ID, SignalSHA, Side             string
	DecisionAt, EndAt, IntendedLots int64
}
type C178Plan struct {
	Scope, DatasetSHA, VersionSHA, InstrumentSHA, VenueSHA, WorldSHA, CostSHA, PriceUnit, LotUnit, CashUnit string
	FrozenAt, Cutoff                                                                                        int64
	Slots                                                                                                   []C178Slot
}
type C178Reference struct {
	ID, PlanSHA, SlotID, SignalSHA, WorldSHA, ReceiptSHA                      string
	EntryAt, ExitAt, EntryAvailableAt, ExitAvailableAt, EntryTicks, ExitTicks int64
}
type C178Stress struct {
	ID, PlanSHA, SlotID, ReferenceSHA, CostSHA, Status, ReceiptSHA                                                                                                                                                                                                                                      string
	QueueAt, QueueAvailableAt, QueueAheadLots, ObservedQueueConsumptionLots, FilledLots, EntryAt, EntryAvailableAt, ExitAt, ExitAvailableAt, FinalAvailableAt, EntryTicks, ExitTicks, FeeAtoms, FundingDebitAtoms, IncrementalSlipAtoms, FailureCostAtoms, ConsumptionThroughAt, ConsumptionAvailableAt int64
}
type C178Row struct {
	ID, Status, StressStatus                                                            string
	ReferenceKnown, StressKnown, Matched                                                bool
	RetrospectiveCapChecked                                                             bool
	QueueAvailableAt, ConsumptionThroughAt, ConsumptionAvailableAt                      int64
	IntendedLots, FilledLots, UnfilledLots, DelayMillis, ReferenceNet, StressNet, Delta int64
}
type C178Metrics struct {
	Known, Negative                               int
	KnownNet, FullNet, FullDrawdown, FullLeftTail int64
	Complete                                      bool
}
type C178Report struct {
	PlanSHA, Status, EconomicStatus                                                         string
	Cutoff                                                                                  int64
	Expected, Due, NotDue, Matched, Unknown, FullFills, PartialFills, NoFills, Flat, Failed int
	Reference, Stress                                                                       C178Metrics
	MatchedReferenceNet, MatchedStressNet, MatchedDelta                                     int64
	Rows                                                                                    []C178Row
	ActualVerified, IndependentAlpha, TradingPermitted                                      bool
}

func c178SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func c178Hash(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte("C178-synthetic-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func c178Price(v int64) bool { return v > 0 && v <= C178MaxUnits }
func c178Cost(v int64) bool  { return v >= -C178MaxCost && v <= C178MaxCost }
func C178PlanSHA(p C178Plan) string {
	if p.Scope != "SYNTHETIC_INTRADAY_STRESS_ONLY" || p.PriceUnit != "QUOTE_ATOM_PER_BASE_LOT" || p.LotUnit != "BASE_LOT" || p.CashUnit != "QUOTE_ATOM" || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || len(p.Slots) < 1 || len(p.Slots) > C178MaxSlots {
		return ""
	}
	for _, h := range []string{p.DatasetSHA, p.VersionSHA, p.InstrumentSHA, p.VenueSHA, p.WorldSHA, p.CostSHA} {
		if !c178SHA(h) {
			return ""
		}
	}
	seen := map[string]bool{}
	prev := p.FrozenAt
	for _, v := range p.Slots {
		if !c178SHA(v.ID) || !c178SHA(v.SignalSHA) || seen[v.ID] || v.DecisionAt < prev || v.DecisionAt <= p.FrozenAt || v.EndAt <= v.DecisionAt || v.EndAt-v.DecisionAt > 86400000 || v.IntendedLots < 0 || v.IntendedLots > C178MaxUnits || (v.Side != "LONG" && v.Side != "SHORT" && v.Side != "FLAT") || (v.Side == "FLAT") != (v.IntendedLots == 0) {
			return ""
		}
		seen[v.ID] = true
		prev = v.EndAt
	}
	p.Cutoff = 0
	return c178Hash(p)
}
func C178ReferenceSHA(r C178Reference) string {
	for _, v := range []string{r.ID, r.PlanSHA, r.SlotID, r.SignalSHA, r.WorldSHA} {
		if !c178SHA(v) {
			return ""
		}
	}
	if r.EntryAt <= 0 || r.ExitAt <= r.EntryAt || r.EntryAvailableAt < r.EntryAt || r.ExitAvailableAt < r.ExitAt || !c178Price(r.EntryTicks) || !c178Price(r.ExitTicks) {
		return ""
	}
	r.ReceiptSHA = ""
	return c178Hash(r)
}
func C178StressSHA(r C178Stress) string {
	for _, v := range []string{r.ID, r.PlanSHA, r.SlotID, r.ReferenceSHA, r.CostSHA} {
		if !c178SHA(v) {
			return ""
		}
	}
	if r.FinalAvailableAt <= 0 || r.QueueAheadLots < 0 || r.QueueAheadLots > C178MaxUnits || r.ObservedQueueConsumptionLots < 0 || r.ObservedQueueConsumptionLots > C178MaxUnits || r.FilledLots < 0 || r.FilledLots > C178MaxUnits || !c178Cost(r.FeeAtoms) || r.FeeAtoms < 0 || !c178Cost(r.FundingDebitAtoms) || !c178Cost(r.IncrementalSlipAtoms) || r.IncrementalSlipAtoms < 0 || !c178Cost(r.FailureCostAtoms) || r.FailureCostAtoms < 0 {
		return ""
	}
	switch r.Status {
	case "SYNTHETIC_CLOSED":
		if r.FilledLots == 0 || !c178Price(r.EntryTicks) || !c178Price(r.ExitTicks) || r.EntryAt <= 0 || r.EntryAvailableAt < r.EntryAt || r.ExitAt <= r.EntryAt || r.ExitAvailableAt < r.ExitAt || r.FinalAvailableAt < r.EntryAvailableAt || r.FinalAvailableAt < r.ExitAvailableAt || r.FailureCostAtoms != 0 {
			return ""
		}
	case "NO_FILL", "FLAT", "FAILED":
		if r.FilledLots != 0 || r.EntryAt != 0 || r.EntryAvailableAt != 0 || r.ExitAt != 0 || r.ExitAvailableAt != 0 || r.EntryTicks != 0 || r.ExitTicks != 0 || r.FundingDebitAtoms != 0 || r.IncrementalSlipAtoms != 0 {
			return ""
		}
		if r.Status != "FAILED" && (r.FeeAtoms != 0 || r.FailureCostAtoms != 0) {
			return ""
		}
	default:
		return ""
	}
	r.ReceiptSHA = ""
	return c178Hash(r)
}
func c178Net(side string, entry, exit, lots int64) int64 {
	if side == "SHORT" {
		return (entry - exit) * lots
	}
	return (exit - entry) * lots
}
func c178Metrics(v []int64, complete bool) C178Metrics {
	m := C178Metrics{Known: len(v), Complete: complete}
	var eq, peak int64
	for _, x := range v {
		m.KnownNet += x
		if x < 0 {
			m.Negative++
		}
		if complete {
			eq += x
			if eq > peak {
				peak = eq
			}
			if peak-eq > m.FullDrawdown {
				m.FullDrawdown = peak - eq
			}
		}
	}
	if complete && len(v) > 0 {
		m.FullNet = m.KnownNet
		a := append([]int64(nil), v...)
		sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
		m.FullLeftTail = a[(len(a)+19)/20-1]
	}
	return m
}

// Reference full-size mark-to-mark is a synthetic frictionless comparator,
// never a fill. Stress consumes separate caller-supplied synthetic terminal
// receipts (no generated fills); queue volume is only a conservative consistency
// cap on FILLED lots, not actual execution proof. Queue evidence must be available and consumption measured through and available by declared entry. Incremental slippage is an
// explicitly additional cash debit beyond supplied fill prices. Funding debit
// may be a credit. Closed-window additive net/drawdown and empirical 5% lower
// rank only on complete full census; actual trading costs/results UNKNOWN.
func C178Audit(p C178Plan, refs []C178Reference, stress []C178Stress) (C178Report, error) {
	bad := func() (C178Report, error) { return C178Report{}, fmt.Errorf("INVALID synthetic stress evidence") }
	h := C178PlanSHA(p)
	if h == "" || len(refs) > 2*C178MaxSlots || len(stress) > 2*C178MaxSlots {
		return bad()
	}
	slots := map[string]C178Slot{}
	for _, v := range p.Slots {
		slots[v.ID] = v
	}
	ids := map[string]bool{}
	rb := map[string]C178Reference{}
	sb := map[string]C178Stress{}
	for _, r := range refs {
		if r.EntryAvailableAt > p.Cutoff || r.ExitAvailableAt > p.Cutoff {
			continue
		}
		if !c178SHA(r.ReceiptSHA) || C178ReferenceSHA(r) != r.ReceiptSHA || r.PlanSHA != h || r.WorldSHA != p.WorldSHA || ids[r.ID] {
			return bad()
		}
		v, ok := slots[r.SlotID]
		if !ok || r.SignalSHA != v.SignalSHA || r.EntryAt != v.DecisionAt || r.ExitAt != v.EndAt {
			return bad()
		}
		if _, ok := rb[r.SlotID]; ok {
			return bad()
		}
		ids[r.ID] = true
		rb[r.SlotID] = r
	}
	for _, r := range stress {
		if r.FinalAvailableAt > p.Cutoff {
			continue
		}
		if !c178SHA(r.ReceiptSHA) || C178StressSHA(r) != r.ReceiptSHA || r.PlanSHA != h || r.CostSHA != p.CostSHA || ids[r.ID] {
			return bad()
		}
		v, ok := slots[r.SlotID]
		if !ok || r.FinalAvailableAt < v.EndAt || r.FilledLots > v.IntendedLots || (r.Status == "FLAT") != (v.Side == "FLAT") {
			return bad()
		}
		if _, ok := sb[r.SlotID]; ok {
			return bad()
		}
		if r.Status == "FLAT" {
			if r.QueueAt != 0 || r.QueueAvailableAt != 0 || r.QueueAheadLots != 0 || r.ObservedQueueConsumptionLots != 0 || r.ConsumptionThroughAt != 0 || r.ConsumptionAvailableAt != 0 {
				return bad()
			}
		} else {
			if r.QueueAt < v.DecisionAt || r.QueueAt >= v.EndAt || r.QueueAvailableAt < r.QueueAt || r.QueueAvailableAt > r.FinalAvailableAt || r.ConsumptionThroughAt < r.QueueAt || r.ConsumptionThroughAt > v.EndAt || r.ConsumptionAvailableAt < r.ConsumptionThroughAt || r.ConsumptionAvailableAt < r.QueueAvailableAt || r.ConsumptionAvailableAt > r.FinalAvailableAt {
				return bad()
			}
			if r.Status == "SYNTHETIC_CLOSED" {
				if r.EntryAt < r.QueueAt || r.QueueAvailableAt > r.EntryAt || r.ConsumptionThroughAt > r.EntryAt || r.ConsumptionAvailableAt > r.EntryAt || r.ExitAt != v.EndAt || r.FilledLots > r.ObservedQueueConsumptionLots-r.QueueAheadLots {
					return bad()
				}
			}
		}
		if m, ok := rb[r.SlotID]; ok && (r.ReferenceSHA != m.ReceiptSHA || r.FinalAvailableAt < m.ExitAvailableAt || r.FinalAvailableAt < m.EntryAvailableAt) {
			return bad()
		}
		ids[r.ID] = true
		sb[r.SlotID] = r
	}
	out := C178Report{PlanSHA: h, Status: "UNKNOWN_INCOMPLETE", EconomicStatus: "UNKNOWN_NO_ACTUAL_EXECUTION", Cutoff: p.Cutoff, Expected: len(p.Slots)}
	var refVals, stressVals []int64
	for _, v := range p.Slots {
		r := C178Row{ID: v.ID, IntendedLots: v.IntendedLots, Status: "NOT_DUE"}
		if v.EndAt > p.Cutoff {
			out.NotDue++
			out.Rows = append(out.Rows, r)
			continue
		}
		out.Due++
		r.Status = "UNKNOWN"
		m, mk := rb[v.ID]
		x, xk := sb[v.ID]
		if mk {
			r.ReferenceKnown = true
			r.ReferenceNet = c178Net(v.Side, m.EntryTicks, m.ExitTicks, v.IntendedLots)
			refVals = append(refVals, r.ReferenceNet)
		}
		if mk && xk {
			r.StressKnown = true
			r.StressStatus = x.Status
			r.Matched = true
			r.Status = "MATCHED_SYNTHETIC_ONLY"
			r.FilledLots = x.FilledLots
			r.UnfilledLots = v.IntendedLots - x.FilledLots
			gross := int64(0)
			if x.Status == "SYNTHETIC_CLOSED" {
				r.DelayMillis = x.EntryAt - v.DecisionAt
				r.RetrospectiveCapChecked = true
				r.QueueAvailableAt = x.QueueAvailableAt
				r.ConsumptionThroughAt = x.ConsumptionThroughAt
				r.ConsumptionAvailableAt = x.ConsumptionAvailableAt
				gross = c178Net(v.Side, x.EntryTicks, x.ExitTicks, x.FilledLots)
				if x.FilledLots == v.IntendedLots {
					out.FullFills++
				} else {
					out.PartialFills++
				}
			} else {
				switch x.Status {
				case "NO_FILL":
					out.NoFills++
				case "FLAT":
					out.Flat++
				case "FAILED":
					out.Failed++
				}
			}
			r.StressNet = gross - x.FeeAtoms - x.FundingDebitAtoms - x.IncrementalSlipAtoms - x.FailureCostAtoms
			r.Delta = r.StressNet - r.ReferenceNet
			stressVals = append(stressVals, r.StressNet)
			out.Matched++
			out.MatchedReferenceNet += r.ReferenceNet
			out.MatchedStressNet += r.StressNet
			out.MatchedDelta += r.Delta
		} else {
			out.Unknown++
		}
		out.Rows = append(out.Rows, r)
	}
	out.Reference = c178Metrics(refVals, len(refVals) == out.Expected)
	out.Stress = c178Metrics(stressVals, len(stressVals) == out.Expected)
	if out.Matched == out.Expected {
		out.Status = "COMPLETE_SYNTHETIC_STRESS_ONLY"
	}
	return out, nil
}
