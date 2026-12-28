package strategy

import (
	"errors"
	"strings"
)

const c300MaxSlots = 4096
const c300MaxValue int64 = 1000000000
const (
	C300Unknown = "UNKNOWN"
	C300Flat    = "FLAT"
	C300NoFill  = "NO_FILL"
	C300Filled  = "SYNTHETIC_CLOSED"
	C300Failed  = "SYNTHETIC_FAILURE_CLOSED"
)

type C300Identity struct{ DatasetVersion, Partition, Instrument, Venue, Source, SignalVersion, ExpectationVersion, RiskVersion, CandidateID, BaselineID, CandidateVersion, BaselineVersion, CostModelVersion, Unit string }
type C300Slot struct {
	ID                string
	DecisionAt, EndAt int64
}
type C300Plan struct {
	Identity                                      C300Identity
	FrozenAt, Cutoff, MinExpectedNetBP, MaxRiskBP int64
	Slots                                         []C300Slot
}
type C300Evidence struct {
	ID, Version          string
	EventAt, AvailableAt int64
	Known                bool
}
type C300Signal struct {
	Evidence C300Evidence
	Supports bool
}
type C300Expectation struct {
	Evidence      C300Evidence
	ExpectedNetBP int64
}
type C300Risk struct {
	Evidence             C300Evidence
	Allows               bool
	RequestedBP, LimitBP int64
}
type C300Outcome struct {
	EvidenceID, StrategyID, Version, Status                string
	Start, End, AvailableAt                                int64
	Gross, Fee, Slippage, Funding, FailureCost, RiskUsedBP int64 // integer BP of fixed synthetic notional, costs separate
}
type C300Row struct {
	Identity            C300Identity
	Slot                C300Slot
	Signal              C300Signal
	Expectation         C300Expectation
	Risk                C300Risk
	Candidate, Baseline C300Outcome
}
type C300Economics struct{ Gross, Fee, Slippage, Funding, FailureCost, RiskUsedBP int64 }
type C300Audit struct {
	Slot                                                                                             C300Slot
	Gate                                                                                             string
	SignalDenied, ExpectationDenied, RiskDenied, MissingGate, PolicyViolation, BaselineRiskViolation bool
	CandidateStatus, BaselineStatus                                                                  string
	SignalEvidenceID, ExpectationEvidenceID, RiskEvidenceID, CandidateEvidenceID, BaselineEvidenceID string
	CandidateEconomics, BaselineEconomics                                                            C300Economics
	CandidateReceiptKnown, BaselineReceiptKnown, CandidateComparable, BaselineComparable, Matched    bool
	CandidateNet, BaselineNet, MatchedDelta                                                          int64
}
type C300LegStats struct {
	Expected, Comparable, Unknown, Flat, NoFill, Closed, Failed, Negative int
	KnownNetSum, WorstKnownNet                                            int64
	KnownGross, KnownFee, KnownSlippage, KnownFunding, KnownFailureCost   int64
	Complete                                                              bool
	FullNet, FullDrawdown                                                 int64 // chronological closed-window equity, only complete cohort
}
type C300Report struct {
	Identity                                                                                                                 C300Identity
	Scope, ActualOOSStatus                                                                                                   string
	FrozenAt, Cutoff, MinExpectedNetBP, MaxRiskBP                                                                            int64
	Expected, Observed, Missing, Eligible, Denied, GateUnknown, PolicyViolations, BaselineRiskViolations, Matched, Unmatched int
	MatchedDelta                                                                                                             int64
	Complete                                                                                                                 bool
	Candidate, Baseline                                                                                                      C300LegStats
	Audits                                                                                                                   []C300Audit
}

func c300ID(s string) bool   { return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s }
func c300Value(v int64) bool { return v >= -c300MaxValue && v <= c300MaxValue }
func c300Cost(v int64) bool  { return v >= 0 && v <= c300MaxValue }

// C300AuditComparison joins independent version-frozen signal, expectation,
// risk and paired synthetic closure receipts against a preregistered fixture
// holdout cohort. It does not implement any person's strategy, generate
// signals/orders, train, optimize, or claim actual OOS. Known gate vetoes
// are distinct from missing evidence; policy-breaching outcomes retained
// for failure audit but excluded from comparable metrics.
func C300AuditComparison(p C300Plan, rows []C300Row) (C300Report, error) {
	fail := func() (C300Report, error) { return C300Report{}, errors.New("invalid frozen C300 evidence audit") }
	id := p.Identity
	for _, s := range []string{id.DatasetVersion, id.Instrument, id.Venue, id.Source, id.SignalVersion, id.ExpectationVersion, id.RiskVersion, id.CandidateID, id.BaselineID, id.CandidateVersion, id.BaselineVersion, id.CostModelVersion} {
		if !c300ID(s) {
			return fail()
		}
	}
	if id.Partition != "SYNTHETIC_HOLDOUT" || id.Unit != "BP_FIXED_SYNTHETIC_NOTIONAL" || id.CandidateID == id.BaselineID || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || !c300Value(p.MinExpectedNetBP) || p.MaxRiskBP <= 0 || p.MaxRiskBP > c300MaxValue || len(p.Slots) == 0 || len(p.Slots) > c300MaxSlots || len(rows) > len(p.Slots) {
		return fail()
	}
	expected := map[string]C300Slot{}
	prev := p.FrozenAt
	for _, s := range p.Slots {
		if !c300ID(s.ID) || s.DecisionAt < prev || s.EndAt <= s.DecisionAt {
			return fail()
		}
		if _, ok := expected[s.ID]; ok {
			return fail()
		}
		expected[s.ID] = s
		prev = s.EndAt
	}
	by := map[string]C300Row{}
	evidenceIDs := map[string]bool{}
	unique := func(s string) bool {
		if !c300ID(s) || evidenceIDs[s] {
			return false
		}
		evidenceIDs[s] = true
		return true
	}
	for _, r := range rows {
		s, ok := expected[r.Slot.ID]
		if !ok || r.Identity != id || r.Slot != s || s.DecisionAt > p.Cutoff {
			return fail()
		}
		if _, ok := by[s.ID]; ok {
			return fail()
		}
		validE := func(v C300Evidence, version string) bool {
			if !v.Known {
				return v == (C300Evidence{})
			}
			return v.Version == version && v.EventAt > 0 && v.AvailableAt >= v.EventAt && v.AvailableAt <= s.DecisionAt && unique(v.ID)
		}
		if !validE(r.Signal.Evidence, id.SignalVersion) || !validE(r.Expectation.Evidence, id.ExpectationVersion) || !validE(r.Risk.Evidence, id.RiskVersion) {
			return fail()
		}
		if !r.Signal.Evidence.Known && r.Signal.Supports || !r.Expectation.Evidence.Known && r.Expectation.ExpectedNetBP != 0 || !c300Value(r.Expectation.ExpectedNetBP) {
			return fail()
		}
		if !r.Risk.Evidence.Known {
			if r.Risk.Allows || r.Risk.RequestedBP != 0 || r.Risk.LimitBP != 0 {
				return fail()
			}
		} else if r.Risk.LimitBP != p.MaxRiskBP || r.Risk.RequestedBP <= 0 || r.Risk.RequestedBP > c300MaxValue || r.Risk.Allows && r.Risk.RequestedBP > p.MaxRiskBP {
			return fail()
		}
		validO := func(o C300Outcome, strategyID, version string) bool {
			if o.Status == C300Unknown {
				return o == (C300Outcome{Status: C300Unknown})
			}
			if o.StrategyID != strategyID || o.Version != version || o.Start != s.DecisionAt || o.End != s.EndAt || o.AvailableAt < o.End || o.AvailableAt > p.Cutoff || !unique(o.EvidenceID) || !c300Value(o.Gross) || !c300Cost(o.Fee) || !c300Cost(o.Slippage) || !c300Value(o.Funding) || !c300Cost(o.FailureCost) || !c300Cost(o.RiskUsedBP) {
				return false
			}
			switch o.Status {
			case C300Flat, C300NoFill:
				return o.Gross == 0 && o.Fee == 0 && o.Slippage == 0 && o.Funding == 0 && o.FailureCost == 0 && o.RiskUsedBP == 0
			case C300Filled:
				return o.RiskUsedBP > 0 && o.FailureCost == 0
			case C300Failed:
				return o.RiskUsedBP > 0
			}
			return false
		}
		if !validO(r.Candidate, id.CandidateID, id.CandidateVersion) || !validO(r.Baseline, id.BaselineID, id.BaselineVersion) {
			return fail()
		}
		by[s.ID] = r
	}
	out := C300Report{Identity: id, Scope: "SYNTHETIC_INTEGRATION_FAILURE_AUDIT_NOT_JJ_SIMON_OR_REAL_OOS", ActualOOSStatus: "HOLD_UNVERIFIED_RULES_RIGHTS_E0_AND_INDEPENDENT_OOS", FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, MinExpectedNetBP: p.MinExpectedNetBP, MaxRiskBP: p.MaxRiskBP, Expected: len(p.Slots), Observed: len(by), Missing: len(p.Slots) - len(by)}
	out.Candidate.Expected = out.Expected
	out.Baseline.Expected = out.Expected
	net := func(v C300Outcome) int64 { return v.Gross - v.Fee - v.Slippage - v.Funding - v.FailureCost }
	var equity, peak, dd [2]int64
	economics := func(o C300Outcome) C300Economics {
		return C300Economics{o.Gross, o.Fee, o.Slippage, o.Funding, o.FailureCost, o.RiskUsedBP}
	}
	accumulate := func(i int, stats *C300LegStats, comparable bool, status string, v int64, e C300Economics) {
		if !comparable {
			stats.Unknown++
			return
		}
		stats.Comparable++
		stats.KnownNetSum += v
		stats.KnownGross += e.Gross
		stats.KnownFee += e.Fee
		stats.KnownSlippage += e.Slippage
		stats.KnownFunding += e.Funding
		stats.KnownFailureCost += e.FailureCost
		if stats.Comparable == 1 || v < stats.WorstKnownNet {
			stats.WorstKnownNet = v
		}
		if v < 0 {
			stats.Negative++
		}
		switch status {
		case C300Flat:
			stats.Flat++
		case C300NoFill:
			stats.NoFill++
		case C300Filled:
			stats.Closed++
		case C300Failed:
			stats.Failed++
		}
		equity[i] += v
		if equity[i] > peak[i] {
			peak[i] = equity[i]
		}
		if peak[i]-equity[i] > dd[i] {
			dd[i] = peak[i] - equity[i]
		}
	}
	for _, s := range p.Slots {
		a := C300Audit{Slot: s, Gate: C300Unknown, CandidateStatus: C300Unknown, BaselineStatus: C300Unknown, MissingGate: true}
		if r, ok := by[s.ID]; ok {
			a.SignalDenied = r.Signal.Evidence.Known && !r.Signal.Supports
			a.ExpectationDenied = r.Expectation.Evidence.Known && r.Expectation.ExpectedNetBP < p.MinExpectedNetBP
			a.RiskDenied = r.Risk.Evidence.Known && !r.Risk.Allows
			a.MissingGate = !(r.Signal.Evidence.Known && r.Expectation.Evidence.Known && r.Risk.Evidence.Known)
			if a.SignalDenied || a.ExpectationDenied || a.RiskDenied {
				a.Gate = "DENIED"
			} else if !a.MissingGate {
				a.Gate = "ELIGIBLE"
			}
			a.CandidateStatus = r.Candidate.Status
			a.BaselineStatus = r.Baseline.Status
			a.SignalEvidenceID = r.Signal.Evidence.ID
			a.ExpectationEvidenceID = r.Expectation.Evidence.ID
			a.RiskEvidenceID = r.Risk.Evidence.ID
			a.CandidateEvidenceID = r.Candidate.EvidenceID
			a.BaselineEvidenceID = r.Baseline.EvidenceID
			a.CandidateEconomics = economics(r.Candidate)
			a.BaselineEconomics = economics(r.Baseline)
			a.CandidateReceiptKnown = r.Candidate.Status != C300Unknown
			a.BaselineReceiptKnown = r.Baseline.Status != C300Unknown
			if a.CandidateReceiptKnown {
				a.CandidateNet = net(r.Candidate)
				exposure := r.Candidate.Status == C300Filled || r.Candidate.Status == C300Failed
				a.PolicyViolation = (a.Gate == "DENIED" && r.Candidate.Status != C300Flat) || exposure && (r.Candidate.RiskUsedBP > p.MaxRiskBP || r.Risk.Evidence.Known && r.Candidate.RiskUsedBP > r.Risk.RequestedBP)
				a.CandidateComparable = a.Gate != C300Unknown && !a.PolicyViolation
			}
			if a.BaselineReceiptKnown {
				a.BaselineNet = net(r.Baseline)
				a.BaselineRiskViolation = r.Baseline.RiskUsedBP > p.MaxRiskBP
				a.BaselineComparable = !a.BaselineRiskViolation
			}
		}
		switch a.Gate {
		case "ELIGIBLE":
			out.Eligible++
		case "DENIED":
			out.Denied++
		default:
			out.GateUnknown++
		}
		if a.PolicyViolation {
			out.PolicyViolations++
		}
		if a.BaselineRiskViolation {
			out.BaselineRiskViolations++
		}
		accumulate(0, &out.Candidate, a.CandidateComparable, a.CandidateStatus, a.CandidateNet, a.CandidateEconomics)
		accumulate(1, &out.Baseline, a.BaselineComparable, a.BaselineStatus, a.BaselineNet, a.BaselineEconomics)
		if a.CandidateComparable && a.BaselineComparable {
			a.Matched = true
			a.MatchedDelta = a.CandidateNet - a.BaselineNet
			out.Matched++
			out.MatchedDelta += a.MatchedDelta
		} else {
			out.Unmatched++
		}
		out.Audits = append(out.Audits, a)
	}
	out.Complete = out.Unmatched == 0
	for i, v := range []*C300LegStats{&out.Candidate, &out.Baseline} {
		v.Complete = v.Comparable == v.Expected
		if v.Complete {
			v.FullNet = equity[i]
			v.FullDrawdown = dd[i]
		}
	}
	return out, nil
}
