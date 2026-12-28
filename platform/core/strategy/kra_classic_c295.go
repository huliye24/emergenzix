package strategy

import (
	"errors"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const C295MaxOpportunities = 512
const C295MaxRules = 16
const C295MaxBars = 1024
const C295MaxBP int64 = 1000000000
const C295Scope = "SYNTHETIC_HOLDOUT_MARK_AUDIT"

// Legacy scalar classification was not exit sensitivity; retain signature
// but do not count any unbound or nonfinite observations as profit/loss.
type SensitivityResult struct {
	ProfitCount, LossCount, UnknownCount int
	Status                               string
}

func Evaluate(data []float64, _ float64) SensitivityResult {
	return SensitivityResult{UnknownCount: len(data), Status: "UNKNOWN_UNBOUND_EXIT_PATH"}
}

type C295Identity struct{ Scope, Source, DatasetVersion, Instrument, Venue, CostVersion, RuleVersion, Unit string }
type C295Rule struct {
	ID             string
	TakeBP, StopBP int64
	MaxBars        int
}
type C295Opportunity struct {
	ID             string
	EntryAt, EndAt int64
}
type C295Plan struct {
	Identity                     C295Identity
	FrozenAt, Cutoff, StepMillis int64
	BaselineID                   string
	Rules                        []C295Rule
	Opportunities                []C295Opportunity
}
type C295Mark struct {
	Identity         C295Identity
	OpportunityID    string
	At, AvailableAt  int64
	Known, CostKnown bool
	// PriceMoveBP is raw simple nonleveraged price move from entry, not signed position P&L; floor -10000.
	// Costs are cumulative all-in hypothetical-close costs from entry through this mark, not per-bar fees or actual execution.
	PriceMoveBP, FeeBP, SpreadBP, SlippageBP, FundingBP int64
}
type C295Path struct {
	Identity                              C295Identity
	OpportunityID, EntryStatus, Direction string
	// EntryAt is the synthetic event, EntryAvailableAt when its outcome became known, never before event.
	EntryAt, EntryAvailableAt int64
	FailureCostKnown          bool
	FailureCostBP             int64
	Marks                     []C295Mark
}
type C295Outcome struct {
	OpportunityID, RuleID, Status                                         string
	GrossKnown, NetKnown                                                  bool
	ExitAt                                                                int64
	AgeBars                                                               int
	GrossBP, FeeBP, SpreadBP, SlippageBP, FundingBP, FailureCostBP, NetBP int64
}
type C295RuleReport struct {
	Rule                                                                                         C295Rule
	Expected, Observed, NetKnown, Unknown, Target, Stop, Timeout, Flat, NoFill, Failed, Negative int
	FullKnown                                                                                    bool
	NetSumBP, KnownNetSumBP, ClosedWindowDrawdownBP, WorstNetBP, TailSumBP                       int64
	TailCount                                                                                    int
	Outcomes                                                                                     []C295Outcome
}
type C295Pair struct {
	RuleID, BaselineID string
	Expected, Paired   int
	FullKnown          bool
	MatchedDeltaBP     int64
}
type C295Report struct {
	Scope, Status, ActualOOS    string
	Identity                    C295Identity
	Expected, Observed, Missing int
	Rules                       []C295RuleReport
	Pairs                       []C295Pair
	ActualVerified              bool
}

func c295ID(s string) bool {
	return len(s) > 0 && len(s) <= 128 && utf8.ValidString(s) && strings.TrimSpace(s) == s && !strings.EqualFold(s, "unknown") && strings.IndexFunc(s, unicode.IsControl) < 0
}
func c295Signed(v int64) bool { return v >= -C295MaxBP && v <= C295MaxBP }
func c295Cost(v int64) bool   { return v >= 0 && v <= C295MaxBP }

// AuditC295 compares predeclared symmetric price-move thresholds and time
// limits on the same synthetic paths. Direction adjusts cumulative signed
// move from entry. Exit uses the first eligible observed mark, including
// overshoot; no interpolated fill or intrabar crossing is invented. Late
// observations cannot be used as if they were available on time. Closed-
// window drawdown ignores intrawindow excursions; not an execution model.
func AuditC295(p C295Plan, paths []C295Path) (C295Report, error) {
	fail := func() (C295Report, error) {
		return C295Report{Status: "INVALID", ActualOOS: "HOLD"}, errors.New("invalid frozen C295 fixture")
	}
	id := p.Identity
	for _, v := range []string{id.Source, id.DatasetVersion, id.Instrument, id.Venue, id.CostVersion, id.RuleVersion} {
		if !c295ID(v) {
			return fail()
		}
	}
	if id.Scope != C295Scope || id.Unit != "BP_FIXED_SYNTHETIC_NOTIONAL" || p.FrozenAt <= 0 || p.Cutoff < p.FrozenAt || p.StepMillis <= 0 ||
		len(p.Rules) < 2 || len(p.Rules) > C295MaxRules || len(p.Opportunities) == 0 || len(p.Opportunities) > C295MaxOpportunities || len(paths) > len(p.Opportunities) {
		return fail()
	}
	rules := map[string]bool{}
	maxAge := 0
	for _, r := range p.Rules {
		if !c295ID(r.ID) || rules[r.ID] || r.TakeBP <= 0 || !c295Cost(r.TakeBP) || r.StopBP <= 0 || !c295Cost(r.StopBP) || r.MaxBars <= 0 || r.MaxBars > C295MaxBars {
			return fail()
		}
		rules[r.ID] = true
		if r.MaxBars > maxAge {
			maxAge = r.MaxBars
		}
	}
	if !rules[p.BaselineID] || len(p.Rules)*len(p.Opportunities)*maxAge > 2_000_000 {
		return fail()
	}
	expected := map[string]C295Opportunity{}
	last := p.FrozenAt
	for _, o := range p.Opportunities {
		if !c295ID(o.ID) || expected[o.ID].ID != "" || o.EntryAt < last || o.EndAt <= o.EntryAt || o.EndAt > p.Cutoff {
			return fail()
		}
		span := o.EndAt - o.EntryAt
		if span%p.StepMillis != 0 || span/p.StepMillis < int64(maxAge) || span/p.StepMillis > C295MaxBars {
			return fail()
		}
		expected[o.ID] = o
		last = o.EndAt
	}
	by := map[string]C295Path{}
	for _, path := range paths {
		o, ok := expected[path.OpportunityID]
		if !ok || by[path.OpportunityID].OpportunityID != "" || path.Identity != id || path.EntryAt != o.EntryAt ||
			path.EntryAvailableAt < 0 || path.EntryAvailableAt > p.Cutoff || len(path.Marks) > C295MaxBars {
			return fail()
		}
		switch path.EntryStatus {
		case "UNKNOWN":
			if path.EntryAvailableAt != 0 || path.Direction != "" || path.FailureCostKnown || path.FailureCostBP != 0 || len(path.Marks) != 0 {
				return fail()
			}
		case "FLAT", "NO_FILL":
			if path.EntryAvailableAt < o.EntryAt || path.Direction != "" || path.FailureCostKnown || path.FailureCostBP != 0 || len(path.Marks) != 0 {
				return fail()
			}
		case "FAILED":
			if path.EntryAvailableAt < o.EntryAt || path.Direction != "" || !c295Cost(path.FailureCostBP) || (!path.FailureCostKnown && path.FailureCostBP != 0) || len(path.Marks) != 0 {
				return fail()
			}
		case "FILLED":
			if path.EntryAvailableAt < o.EntryAt || (path.Direction != "LONG" && path.Direction != "SHORT") || path.FailureCostKnown || path.FailureCostBP != 0 {
				return fail()
			}
		default:
			return fail()
		}
		prev := o.EntryAt
		for _, m := range path.Marks {
			if m.Identity != id || m.OpportunityID != o.ID || m.At <= prev || m.At > o.EndAt || (m.At-o.EntryAt)%p.StepMillis != 0 || m.AvailableAt < m.At {
				return fail()
			}
			prev = m.At
			// After-cutoff payload must not influence fit or any past result.
			if m.AvailableAt > p.Cutoff {
				continue
			}
			if !m.Known && (m.PriceMoveBP != 0 || m.CostKnown) || !c295Signed(m.PriceMoveBP) || m.PriceMoveBP < -10000 || !c295Cost(m.FeeBP) || !c295Cost(m.SpreadBP) || !c295Cost(m.SlippageBP) || !c295Signed(m.FundingBP) ||
				!m.CostKnown && (m.FeeBP != 0 || m.SpreadBP != 0 || m.SlippageBP != 0 || m.FundingBP != 0) {
				return fail()
			}
		}
		by[o.ID] = path
	}
	out := C295Report{Scope: C295Scope, Status: "SYNTHETIC_COMPARISON_ONLY", ActualOOS: "HOLD_UNVERIFIED_RULES_E0_AND_REAL_OOS", Identity: id, Expected: len(p.Opportunities), Observed: len(paths), Missing: len(p.Opportunities) - len(paths)}
	for _, rule := range p.Rules {
		rr := C295RuleReport{Rule: rule, Expected: out.Expected, Observed: out.Observed}
		nets := []int64{}
		var equity, peak, drawdown int64
		for _, o := range p.Opportunities {
			a := C295Outcome{OpportunityID: o.ID, RuleID: rule.ID, Status: "UNKNOWN"}
			if path, ok := by[o.ID]; ok {
				switch path.EntryStatus {
				case "FLAT", "NO_FILL":
					a.Status = path.EntryStatus
					a.GrossKnown = true
					a.NetKnown = true
				case "FAILED":
					a.Status = "FAILED"
					a.GrossKnown = true
					a.NetKnown = path.FailureCostKnown
					if a.NetKnown {
						a.FailureCostBP = path.FailureCostBP
						a.NetBP = -a.FailureCostBP
					}
				case "FILLED":
					// Entry receipt was not visible at the synthetic entry event;
					// do not reconstruct a rule path from earlier marks.
					if path.EntryAvailableAt != o.EntryAt {
						a.Status = "UNKNOWN_LATE_ENTRY"
						break
					}
					index := 0
					for k := 1; k <= rule.MaxBars; k++ {
						at := o.EntryAt + int64(k)*p.StepMillis
						if index >= len(path.Marks) || path.Marks[index].At != at {
							break
						}
						m := path.Marks[index]
						index++
						// A delayed mark cannot retrospectively execute this rule.
						if m.AvailableAt != m.At || !m.Known {
							break
						}
						move := m.PriceMoveBP
						if path.Direction == "SHORT" {
							move = -move
						}
						reason := ""
						switch {
						case move >= rule.TakeBP:
							reason = "TARGET"
						case move <= -rule.StopBP:
							reason = "STOP"
						case k == rule.MaxBars:
							reason = "TIMEOUT"
						}
						if reason == "" {
							continue
						}
						a.Status = reason
						a.ExitAt = at
						a.AgeBars = k
						a.GrossKnown = true
						a.GrossBP = move
						a.NetKnown = m.CostKnown
						if a.NetKnown {
							a.FeeBP = m.FeeBP
							a.SpreadBP = m.SpreadBP
							a.SlippageBP = m.SlippageBP
							a.FundingBP = m.FundingBP
							a.NetBP = move - a.FeeBP - a.SpreadBP - a.SlippageBP - a.FundingBP
						}
						break
					}
				}
			}
			rr.Outcomes = append(rr.Outcomes, a)
			switch a.Status {
			case "TARGET":
				rr.Target++
			case "STOP":
				rr.Stop++
			case "TIMEOUT":
				rr.Timeout++
			case "FLAT":
				rr.Flat++
			case "NO_FILL":
				rr.NoFill++
			case "FAILED":
				rr.Failed++
			}
			if a.NetKnown {
				rr.NetKnown++
				rr.KnownNetSumBP += a.NetBP
				nets = append(nets, a.NetBP)
				if a.NetBP < 0 {
					rr.Negative++
				}
				equity += a.NetBP
				if equity > peak {
					peak = equity
				}
				if peak-equity > drawdown {
					drawdown = peak - equity
				}
			} else {
				rr.Unknown++
			}
		}
		rr.FullKnown = rr.NetKnown == rr.Expected
		if rr.FullKnown {
			rr.NetSumBP = equity
			rr.ClosedWindowDrawdownBP = drawdown
			sort.Slice(nets, func(i, j int) bool { return nets[i] < nets[j] })
			rr.WorstNetBP = nets[0]
			rr.TailCount = (len(nets) + 9) / 10
			for _, v := range nets[:rr.TailCount] {
				rr.TailSumBP += v
			}
		} else {
			out.Status = "UNKNOWN_INCOMPLETE_COMPARISON"
		}
		out.Rules = append(out.Rules, rr)
	}
	var baseline C295RuleReport
	for _, r := range out.Rules {
		if r.Rule.ID == p.BaselineID {
			baseline = r
			break
		}
	}
	for _, r := range out.Rules {
		if r.Rule.ID == p.BaselineID {
			continue
		}
		pair := C295Pair{RuleID: r.Rule.ID, BaselineID: p.BaselineID, Expected: out.Expected}
		for i, a := range r.Outcomes {
			b := baseline.Outcomes[i]
			if a.NetKnown && b.NetKnown {
				pair.Paired++
				pair.MatchedDeltaBP += a.NetBP - b.NetBP
			}
		}
		pair.FullKnown = pair.Paired == pair.Expected
		out.Pairs = append(out.Pairs, pair)
	}
	return out, nil
}
