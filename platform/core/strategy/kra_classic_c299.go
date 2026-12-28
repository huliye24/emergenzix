package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

const C299MaxSlots = 1024
const C299MaxAtoms int64 = 1000000000000

type C299Slot struct {
	ID, SignalSHA     string
	DecisionAt, EndAt int64
}
type C299Plan struct {
	Scope, DatasetSHA, VersionSHA, WorldSHA, SignalRuleSHA, MarketCostSHA, AssessmentRuleSHA, Unit string
	FrozenAt, Cutoff                                                                               int64
	Slots                                                                                          []C299Slot
}
type C299Market struct {
	ID, PlanSHA, SlotID, SignalSHA, WorldSHA, CostSHA, Status, ReceiptSHA                    string
	EndAt, AvailableAt, GrossAtoms, FeeAtoms, FundingDebitAtoms, SlipAtoms, FailureCostAtoms int64
}
type C299Assessment struct {
	ID, PlanSHA, SlotID, MarketReceiptSHA, RuleSHA, Status, ReceiptSHA      string
	EndAt, AvailableAt, InstitutionalAdjustmentAtoms, InstitutionalFeeAtoms int64
}
type C299Row struct {
	ID, Status, MarketStatus, AssessmentStatus   string
	MarketKnown, Matched                         bool
	MarketNet, AssessmentNet, InstitutionalDelta int64
}
type C299Metrics struct {
	Known, Flat, NoFill, Failed, Negative         int
	KnownNet, FullNet, FullDrawdown, FullLeftTail int64
	Complete                                      bool
}
type C299Report struct {
	PlanSHA, Status, Diagnostic, ActualSourceStatus                   string
	Cutoff                                                            int64
	Expected, Due, NotDue, Matched, Unknown                           int
	Ordinary, Assessment                                              C299Metrics
	MatchedMarketSum, MatchedAssessmentSum, MatchedInstitutionalDelta int64
	Rows                                                              []C299Row
	ActualVerified, IndependentAlpha, TradingPermitted                bool
}

func c299SHA(s string) bool {
	if len(s) != 64 || s == "0000000000000000000000000000000000000000000000000000000000000000" {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s
}
func c299Hash(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(append([]byte("C299-synthetic-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func c299Bound(v int64) bool { return v >= -C299MaxAtoms && v <= C299MaxAtoms }
func C299PlanSHA(p C299Plan) string {
	if p.Scope != "SYNTHETIC_MATCHED_MODELS_ONLY" || p.Unit != "SYNTHETIC_CASH_ATOM" || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || len(p.Slots) < 1 || len(p.Slots) > C299MaxSlots {
		return ""
	}
	for _, x := range []string{p.DatasetSHA, p.VersionSHA, p.WorldSHA, p.SignalRuleSHA, p.MarketCostSHA, p.AssessmentRuleSHA} {
		if !c299SHA(x) {
			return ""
		}
	}
	seen := map[string]bool{}
	prev := p.FrozenAt
	for _, x := range p.Slots {
		if !c299SHA(x.ID) || !c299SHA(x.SignalSHA) || seen[x.ID] || x.DecisionAt < prev || x.DecisionAt <= p.FrozenAt || x.EndAt <= x.DecisionAt {
			return ""
		}
		seen[x.ID] = true
		prev = x.EndAt
	}
	p.Cutoff = 0
	return c299Hash(p)
}
func C299MarketSHA(r C299Market) string {
	for _, v := range []string{r.ID, r.PlanSHA, r.SlotID, r.SignalSHA, r.WorldSHA, r.CostSHA} {
		if !c299SHA(v) {
			return ""
		}
	}
	if r.EndAt <= 0 || r.AvailableAt < r.EndAt || !c299Bound(r.GrossAtoms) || !c299Bound(r.FeeAtoms) || !c299Bound(r.FundingDebitAtoms) || !c299Bound(r.SlipAtoms) || !c299Bound(r.FailureCostAtoms) || r.FeeAtoms < 0 || r.SlipAtoms < 0 || r.FailureCostAtoms < 0 {
		return ""
	}
	switch r.Status {
	case "FLAT", "NO_FILL":
		if r.GrossAtoms != 0 || r.FeeAtoms != 0 || r.FundingDebitAtoms != 0 || r.SlipAtoms != 0 || r.FailureCostAtoms != 0 {
			return ""
		}
	case "CLOSED":
		if r.FailureCostAtoms != 0 {
			return ""
		}
	case "FAILED":
		if r.GrossAtoms != 0 || r.FundingDebitAtoms != 0 || r.SlipAtoms != 0 {
			return ""
		}
	default:
		return ""
	}
	r.ReceiptSHA = ""
	return c299Hash(r)
}
func C299AssessmentSHA(r C299Assessment) string {
	for _, v := range []string{r.ID, r.PlanSHA, r.SlotID, r.MarketReceiptSHA, r.RuleSHA} {
		if !c299SHA(v) {
			return ""
		}
	}
	if r.EndAt <= 0 || r.AvailableAt < r.EndAt || !c299Bound(r.InstitutionalAdjustmentAtoms) || !c299Bound(r.InstitutionalFeeAtoms) || r.InstitutionalFeeAtoms < 0 {
		return ""
	}
	switch r.Status {
	case "SYNTHETIC_PASS", "SYNTHETIC_FAIL", "SYNTHETIC_FLAT":
	default:
		return ""
	}
	if r.Status == "SYNTHETIC_FLAT" && (r.InstitutionalAdjustmentAtoms != 0 || r.InstitutionalFeeAtoms != 0) {
		return ""
	}
	r.ReceiptSHA = ""
	return c299Hash(r)
}
func c299Metrics(v []int64, complete bool) *C299Metrics {
	m := &C299Metrics{Known: len(v), Complete: complete}
	var top, eq int64
	for _, x := range v {
		m.KnownNet += x
		if x < 0 {
			m.Negative++
		}
		if complete {
			eq += x
			if eq > top {
				top = eq
			}
			if top-eq > m.FullDrawdown {
				m.FullDrawdown = top - eq
			}
		}
	}
	if complete && len(v) > 0 {
		m.FullNet = m.KnownNet
		w := append([]int64(nil), v...)
		sort.Slice(w, func(i, j int) bool { return w[i] < w[j] })
		m.FullLeftTail = w[(len(w)+19)/20-1]
	}
	return m
}

// Matched accounting decomposition only. The two models share exactly one
// frozen signal/world market receipt; institutional delta is separately
// supplied synthetic adjustment minus fee. Not a real evaluation-account
// policy or optimizer, no inferred fills, payout or actual advantage.
// Complete-cohort drawdown uses additive closed-window equity checkpoints;
// left tail is nearest-rank lower 5% of complete window net atoms.
func C299Audit(p C299Plan, markets []C299Market, assessments []C299Assessment) (C299Report, error) {
	bad := func() (C299Report, error) { return C299Report{}, fmt.Errorf("INVALID synthetic matched models") }
	h := C299PlanSHA(p)
	if h == "" || len(markets) > 2*C299MaxSlots || len(assessments) > 2*C299MaxSlots {
		return bad()
	}
	slots := map[string]C299Slot{}
	for _, x := range p.Slots {
		slots[x.ID] = x
	}
	by := map[string]C299Market{}
	ab := map[string]C299Assessment{}
	ids := map[string]bool{}
	for _, x := range markets {
		if x.AvailableAt > p.Cutoff {
			continue
		}
		if !c299SHA(x.ReceiptSHA) || C299MarketSHA(x) != x.ReceiptSHA || x.PlanSHA != h || x.WorldSHA != p.WorldSHA || x.CostSHA != p.MarketCostSHA || ids[x.ID] {
			return bad()
		}
		v, ok := slots[x.SlotID]
		if !ok || x.SignalSHA != v.SignalSHA || x.EndAt != v.EndAt {
			return bad()
		}
		if _, ok := by[x.SlotID]; ok {
			return bad()
		}
		ids[x.ID] = true
		by[x.SlotID] = x
	}
	for _, x := range assessments {
		if x.AvailableAt > p.Cutoff {
			continue
		}
		if !c299SHA(x.ReceiptSHA) || C299AssessmentSHA(x) != x.ReceiptSHA || x.PlanSHA != h || x.RuleSHA != p.AssessmentRuleSHA || ids[x.ID] {
			return bad()
		}
		v, ok := slots[x.SlotID]
		if !ok || x.EndAt != v.EndAt {
			return bad()
		}
		if _, ok := ab[x.SlotID]; ok {
			return bad()
		}
		if m, ok := by[x.SlotID]; ok && (x.MarketReceiptSHA != m.ReceiptSHA || x.AvailableAt < m.AvailableAt || (x.Status == "SYNTHETIC_FLAT" && m.Status != "FLAT")) {
			return bad()
		}
		ids[x.ID] = true
		ab[x.SlotID] = x
	}
	out := C299Report{PlanSHA: h, Status: "UNKNOWN_INCOMPLETE", ActualSourceStatus: "UNKNOWN_NO_REAL_MODEL_OR_SOURCE_EVIDENCE", Cutoff: p.Cutoff, Expected: len(p.Slots)}
	var ordinary, assessed []int64
	var mf, mn, mfail, af, aflat, anofill int
	for _, v := range p.Slots {
		r := C299Row{ID: v.ID, Status: "NOT_DUE"}
		if v.EndAt > p.Cutoff {
			out.NotDue++
			out.Rows = append(out.Rows, r)
			continue
		}
		out.Due++
		r.Status = "UNKNOWN"
		m, mk := by[v.ID]
		a, ak := ab[v.ID]
		if mk {
			r.MarketKnown = true
			r.MarketStatus = m.Status
			r.MarketNet = m.GrossAtoms - m.FeeAtoms - m.FundingDebitAtoms - m.SlipAtoms - m.FailureCostAtoms
			ordinary = append(ordinary, r.MarketNet)
			switch m.Status {
			case "FLAT":
				mf++
			case "NO_FILL":
				mn++
			case "FAILED":
				mfail++
			}
		}
		if mk && ak {
			r.AssessmentStatus = a.Status
			r.InstitutionalDelta = a.InstitutionalAdjustmentAtoms - a.InstitutionalFeeAtoms
			r.AssessmentNet = r.MarketNet + r.InstitutionalDelta
			r.Matched = true
			r.Status = "MATCHED_SYNTHETIC_ONLY"
			out.Matched++
			assessed = append(assessed, r.AssessmentNet)
			out.MatchedMarketSum += r.MarketNet
			out.MatchedAssessmentSum += r.AssessmentNet
			out.MatchedInstitutionalDelta += r.InstitutionalDelta
			if a.Status == "SYNTHETIC_FAIL" {
				af++
			}
			if m.Status == "FLAT" {
				aflat++
			}
			if m.Status == "NO_FILL" {
				anofill++
			}
		} else {
			out.Unknown++
		}
		out.Rows = append(out.Rows, r)
	}
	out.Ordinary = *c299Metrics(ordinary, len(ordinary) == out.Expected)
	out.Ordinary.Flat = mf
	out.Ordinary.NoFill = mn
	out.Ordinary.Failed = mfail
	out.Assessment = *c299Metrics(assessed, len(assessed) == out.Expected)
	out.Assessment.Failed = af
	out.Assessment.Flat = aflat
	out.Assessment.NoFill = anofill
	if out.Matched == out.Expected {
		out.Status = "COMPLETE_SYNTHETIC_DECOMPOSITION_ONLY"
		switch {
		case out.MatchedMarketSum > 0 && out.MatchedInstitutionalDelta > 0:
			out.Diagnostic = "BOTH_POSITIVE_COMPONENTS"
		case out.MatchedMarketSum > 0:
			out.Diagnostic = "POSITIVE_MARKET_COMPONENT_ONLY"
		case out.MatchedInstitutionalDelta > 0:
			out.Diagnostic = "POSITIVE_INSTITUTIONAL_COMPONENT_ONLY"
		default:
			out.Diagnostic = "NEITHER_POSITIVE_COMPONENT"
		}
	}
	return out, nil
}
