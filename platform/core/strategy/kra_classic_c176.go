package strategy

import (
	"fmt"
	"math"
	"strings"
)

const C176MaxTrials = 4096

type C176Identity struct{ Scope, Dataset, Version, Source, Market, ReturnUnit, TimeUnit string }
type C176Plan struct {
	Identity                                                                  C176Identity
	FrozenAt, FirstDecision, Step, Horizon, Cutoff                            int64
	Count                                                                     int
	DeclineThresholdBP, RiskBudgetBP, MaxAbsReturnBP, LongCostBP, ShortCostBP int64
}
type C176Trial struct {
	Identity                              C176Identity
	DecisionAt, PriorAt, PriorAvailableAt int64
	PriorKnown                            bool
	PriorChangeBP                         int64
	OutcomeAt, OutcomeAvailableAt         int64
	OutcomeKnown                          bool
	CommonReturnBP                        int64
}
type C176Row struct {
	DecisionAt, OutcomeAt             int64
	Status                            string
	Eligible, Known                   bool
	ReboundBP, ContinuationBP, FlatBP int64
}
type C176Metric struct {
	Known                           bool
	TotalBP, MaxDrawdownBP, WorstBP int64
}
type C176Report struct {
	Plan                                                        C176Plan
	Expected, Due, NotDue, Eligible, Ineligible, Known, Unknown int
	Rows                                                        []C176Row
	Rebound, Continuation, Flat                                 C176Metric
	Status, EconomicStatus                                      string
	TradingPermitted                                            bool
}

func c176ID(s string) bool { return s != "" && len(s) <= 128 && strings.TrimSpace(s) == s }

// C176Audit compares synthetic unit-notional long rebound, short continuation
// and flat on identical predeclared worlds with a shared worst-loss envelope.
// No real fill, sizing, trade signal or executable risk guarantee. Fixed
// fees/estimated slippage/funding aggregate costs are declared in BP per arm;
// mark-to-mark arithmetic profits are hypothetical, not execution evidence.
// Drawdown is cumulative arithmetic scenario-end BP, NOT intratrial drawdown.
func C176Audit(p C176Plan, rows []C176Trial) (C176Report, error) {
	var z C176Report
	bad := func() (C176Report, error) { return z, fmt.Errorf("invalid C176 frozen synthetic world") }
	id := p.Identity
	if id.Scope != "SYNTHETIC_ENGINEERING" || id.ReturnUnit != "BASIS_POINTS" || id.TimeUnit != "UTC_UNIX_MS" || !c176ID(id.Dataset) || !c176ID(id.Version) || !c176ID(id.Source) || !c176ID(id.Market) || p.Step <= 0 || p.Horizon <= 0 || p.Horizon > p.Step || p.FirstDecision <= p.Step || p.FrozenAt <= 0 || p.FrozenAt >= p.FirstDecision-p.Step || p.Cutoff < p.FrozenAt || p.Count < 1 || p.Count > C176MaxTrials || len(rows) > 2*C176MaxTrials || p.DeclineThresholdBP < 1 || p.DeclineThresholdBP > 10000 || p.MaxAbsReturnBP < 1 || p.MaxAbsReturnBP > 10000 || p.RiskBudgetBP < 1 || p.RiskBudgetBP > 20000 || p.LongCostBP < 0 || p.LongCostBP > 1000 || p.ShortCostBP < 0 || p.ShortCostBP > 1000 || p.MaxAbsReturnBP+p.LongCostBP > p.RiskBudgetBP || p.MaxAbsReturnBP+p.ShortCostBP > p.RiskBudgetBP || int64(p.Count-1) > (math.MaxInt64-p.FirstDecision)/p.Step {
		return bad()
	}
	last := p.FirstDecision + int64(p.Count-1)*p.Step
	if last > math.MaxInt64-p.Horizon {
		return bad()
	}
	by := map[int64]C176Trial{}
	for _, x := range rows {
		if x.PriorAvailableAt > p.Cutoff {
			continue
		}
		if x.DecisionAt < p.FirstDecision || x.DecisionAt > last || (x.DecisionAt-p.FirstDecision)%p.Step != 0 {
			return bad()
		}
		if x.DecisionAt > p.Cutoff {
			if !x.PriorKnown {
				continue
			}
			return bad()
		}
		if x.PriorAvailableAt > x.DecisionAt {
			continue
		}
		if x.Identity != id {
			return bad()
		}
		if _, ok := by[x.DecisionAt]; ok {
			return bad()
		}
		if !x.PriorKnown {
			if x.PriorAt != 0 || x.PriorAvailableAt != 0 || x.PriorChangeBP != 0 {
				return bad()
			}
		} else if x.PriorAt != x.DecisionAt || x.PriorAvailableAt != x.DecisionAt || x.PriorChangeBP < -10000 || x.PriorChangeBP > 10000 {
			return bad()
		}
		by[x.DecisionAt] = x
	}
	r := C176Report{Plan: p, Expected: p.Count, Status: "PARTIAL_OR_UNKNOWN_PAIRED_SCENARIOS", EconomicStatus: "HOLD_NO_EXECUTION_OR_REAL_MARKET"}
	var sums, peaks [3]int64
	var worst, dd [3]int64
	for i := 0; i < p.Count; i++ {
		d := p.FirstDecision + int64(i)*p.Step
		end := d + p.Horizon
		q := C176Row{DecisionAt: d, OutcomeAt: end, Status: "NOT_DUE"}
		if d > p.Cutoff || end > p.Cutoff {
			r.NotDue++
			r.Rows = append(r.Rows, q)
			continue
		}
		r.Due++
		q.Status = "UNKNOWN_PRIOR"
		x, ok := by[d]
		if ok && x.PriorKnown {
			if x.PriorChangeBP > -p.DeclineThresholdBP {
				r.Ineligible++
				q.Known = true
				q.Status = "KNOWN_NO_ELIGIBLE_FALL_NO_EXPOSURE"
			} else {
				r.Eligible++
				q.Eligible = true
				q.Status = "UNKNOWN_COMMON_OUTCOME"
				// A future receipt never affects selection or matured outcome census.
				if x.OutcomeAvailableAt <= p.Cutoff {
					if !x.OutcomeKnown {
						if x.OutcomeAt != 0 || x.OutcomeAvailableAt != 0 || x.CommonReturnBP != 0 {
							return bad()
						}
					} else {
						if x.OutcomeAt != end || x.OutcomeAvailableAt < end || x.CommonReturnBP < -p.MaxAbsReturnBP || x.CommonReturnBP > p.MaxAbsReturnBP {
							return bad()
						}
						q.Known = true
						q.Status = "KNOWN_HYPOTHETICAL_MARK_COMPARISON"
						q.ReboundBP = x.CommonReturnBP - p.LongCostBP
						q.ContinuationBP = -x.CommonReturnBP - p.ShortCostBP
					}
				}
			}
		}
		if q.Known {
			vals := [3]int64{q.ReboundBP, q.ContinuationBP, q.FlatBP}
			for j, v := range vals {
				sums[j] += v
				if sums[j] > peaks[j] {
					peaks[j] = sums[j]
				}
				if peaks[j]-sums[j] > dd[j] {
					dd[j] = peaks[j] - sums[j]
				}
				if r.Known == 0 || v < worst[j] {
					worst[j] = v
				}
			}
			r.Known++
		} else {
			r.Unknown++
		}
		r.Rows = append(r.Rows, q)
	}
	if r.Unknown == 0 && r.NotDue == 0 {
		r.Status = "COMPLETE_SYNTHETIC_PAIRED_MARK_SCENARIOS"
		r.Rebound = C176Metric{true, sums[0], dd[0], worst[0]}
		r.Continuation = C176Metric{true, sums[1], dd[1], worst[1]}
		r.Flat = C176Metric{true, sums[2], dd[2], worst[2]}
	}
	return r, nil
}
