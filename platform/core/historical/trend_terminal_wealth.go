package historical

import (
	"fmt"
	"math/big"
	"time"
)

// T324.5 is a frozen return-ledger adapter, not an allocation or trade model.
// All costs and returns are decimal fractions of each period's opening equity;
// the caller attests gross excludes all listed costs or net includes them all.
// No flows, leverage assumptions, intraperiod marks or settlement are invented.
const T324WealthSchema = "trend-terminal-wealth-v1"
const T324WealthMaxPeriods = 4096
const T324WealthGross = "GROSS_BEFORE_ALL_COSTS"
const T324WealthNet = "NET_INCLUDING_ALL_COSTS"

type T324WealthPeriod struct {
	ID, ContributionGroup string // frozen, non-overlapping attribution: one group per period
	StartAt, EndAt        time.Time
}
type T324WealthPlan struct {
	Schema, ID, MoneyUnit, ReturnBasis, ExternalRiskContractID string
	FrozenAt, Cutoff                                           time.Time
	InitialEquity                                              float64
	TopK                                                       int
	Periods                                                    []T324WealthPeriod
}
type T324WealthRow struct {
	PlanID, PeriodID                             string
	DecisionAt, EventAt, ObservedAt, AvailableAt time.Time
	Return, Fee, Slippage, Funding, Borrow       *float64 // nil is unknown; funding can be a signed credit
}
type T324WealthStep struct {
	Period                                                 T324WealthPeriod
	Status                                                 string
	DecisionAt, EventAt, ObservedAt, AvailableAt           *time.Time
	InputReturn, Fee, Slippage, Funding, Borrow, NetReturn JLM04Value
	EquityBefore, EquityAfter                              JLM04Value
}
type T324WealthReport struct {
	PlanID, MoneyUnit, ReturnBasis, ExternalRiskContractID                            string
	Status                                                                            string
	FrozenAt, Cutoff                                                                  time.Time
	Expected, Observed, Missing, Applied, AfterFailure, ExpectedGroups, AppliedGroups int
	Steps                                                                             []T324WealthStep
	EquityPath                                                                        []float64 // contiguous actual modeled prefix, includes initial value
	FailureAt                                                                         *time.Time
	TerminalWealth, NetProfit, CompoundGrowth, SimpleSum, ObservedMaxDrawdown         JLM04Value
	// Failure stops the model: terminal is the signed residual at failure, not market settlement.
	// Concentration applies only to full nonfailed ledgers; on missing/failure it is UNKNOWN.
	Contributions []PayoffContribution // one group per frozen cohort; only published if complete
	Concentration *PayoffReport
}

func t324WRat(v float64) *big.Rat { return new(big.Rat).SetFloat64(v) }
func t324WFloat(v *big.Rat) JLM04Value {
	f, _ := v.Float64()
	if !sn10Finite(f) || (f == 0 && v.Sign() != 0) {
		return JLM04Value{}
	}
	return jlm04Value(f)
}

func T324AuditTerminalWealth(p T324WealthPlan, rows []T324WealthRow) (T324WealthReport, error) {
	bad := func() (T324WealthReport, error) {
		return T324WealthReport{Status: "INVALID"}, fmt.Errorf("invalid frozen T324.5 return ledger")
	}
	if p.Schema != T324WealthSchema || !jlm01Identifier(p.ID) || !jlm01Identifier(p.MoneyUnit) || !jlm01Identifier(p.ExternalRiskContractID) || (p.ReturnBasis != T324WealthGross && p.ReturnBasis != T324WealthNet) || !jlm04UTC(p.FrozenAt) || !jlm04UTC(p.Cutoff) || p.Cutoff.Before(p.FrozenAt) || !maeMfePositive(p.InitialEquity) || len(p.Periods) > T324WealthMaxPeriods || len(rows) > 2*T324WealthMaxPeriods || p.TopK < 1 {
		return bad()
	}
	out := T324WealthReport{PlanID: p.ID, MoneyUnit: p.MoneyUnit, ReturnBasis: p.ReturnBasis, ExternalRiskContractID: p.ExternalRiskContractID, FrozenAt: p.FrozenAt, Cutoff: p.Cutoff, Expected: len(p.Periods), Status: "UNKNOWN_INCOMPLETE_LEDGER"}
	index := map[string]int{}
	groups := map[string]*big.Rat{}
	var groupOrder []string
	for i, v := range p.Periods {
		if !jlm01Identifier(v.ID) || !jlm01Identifier(v.ContributionGroup) || !jlm04UTC(v.StartAt) || !jlm04UTC(v.EndAt) || !v.StartAt.After(p.FrozenAt) || !v.EndAt.After(v.StartAt) || (i > 0 && !v.StartAt.Equal(p.Periods[i-1].EndAt)) {
			return bad()
		}
		if _, ok := index[v.ID]; ok {
			return bad()
		}
		index[v.ID] = i
		if _, ok := groups[v.ContributionGroup]; !ok {
			groups[v.ContributionGroup] = new(big.Rat)
			groupOrder = append(groupOrder, v.ContributionGroup)
		}
	}
	out.ExpectedGroups = len(groups)
	if (len(groups) > 0 && p.TopK > len(groups)) || (len(groups) == 0 && p.TopK != 1) {
		return bad()
	}
	observed := make([]*T324WealthRow, len(p.Periods))
	prev := -1
	for _, x := range rows {
		// Exclude trusted future availability before all content and identity checks.
		if jlm04UTC(x.AvailableAt) && x.AvailableAt.After(p.Cutoff) {
			continue
		}
		i, ok := index[x.PeriodID]
		if !ok || x.PlanID != p.ID || i <= prev {
			return bad()
		}
		v := p.Periods[i]
		if !jlm04UTC(x.DecisionAt) || !jlm04UTC(x.EventAt) || !jlm04UTC(x.ObservedAt) || !jlm04UTC(x.AvailableAt) || x.DecisionAt.Before(p.FrozenAt) || x.DecisionAt.After(v.StartAt) || !x.EventAt.Equal(v.EndAt) || x.ObservedAt.Before(x.EventAt) || x.AvailableAt.Before(x.ObservedAt) || x.AvailableAt.After(p.Cutoff) {
			return bad()
		}
		for j, val := range []*float64{x.Return, x.Fee, x.Slippage, x.Funding, x.Borrow} {
			if val != nil && (!sn10Finite(*val) || ((j == 1 || j == 2 || j == 4) && *val < 0)) {
				return bad()
			}
		}
		clone := x
		observed[i] = &clone
		prev = i
		out.Observed++
	}
	if len(p.Periods) == 0 {
		return out, nil
	}
	out.EquityPath = []float64{p.InitialEquity}
	times := []int64{p.Periods[0].StartAt.UnixNano()}
	simple := new(big.Rat)
	appliedGroups := map[string]bool{}
	blocked := false
	for i, v := range p.Periods {
		s := T324WealthStep{Period: v, Status: "UNKNOWN_MISSING_EVIDENCE"}
		x := observed[i]
		complete := x != nil
		if x != nil {
			s.DecisionAt = t324EpTime(x.DecisionAt)
			s.EventAt = t324EpTime(x.EventAt)
			s.ObservedAt = t324EpTime(x.ObservedAt)
			s.AvailableAt = t324EpTime(x.AvailableAt)
			for j, val := range []*float64{x.Return, x.Fee, x.Slippage, x.Funding, x.Borrow} {
				if val == nil {
					complete = false
					continue
				}
				*([]*JLM04Value{&s.InputReturn, &s.Fee, &s.Slippage, &s.Funding, &s.Borrow}[j]) = jlm04Value(*val)
			}
		}
		if !complete {
			out.Missing++
		}
		switch {
		case out.FailureAt != nil:
			s.Status = "AFTER_FAILURE_NOT_APPLIED"
			out.AfterFailure++
		case blocked:
			s.Status = "UNKNOWN_PRIOR_GAP"
		case !complete:
			blocked = true
		default:
			// Exact arithmetic for rate subtraction/product, then a checked binary64
			// period mark. No gross-to-net double subtraction or intermediate overflow.
			net := t324WRat(*x.Return)
			if p.ReturnBasis == T324WealthGross {
				for _, cost := range []*float64{x.Fee, x.Slippage, x.Funding, x.Borrow} {
					net.Sub(net, t324WRat(*cost))
				}
			}
			before := out.EquityPath[len(out.EquityPath)-1]
			after := new(big.Rat).Mul(t324WRat(before), new(big.Rat).Add(new(big.Rat).SetInt64(1), net))
			s.NetReturn = t324WFloat(net)
			mark := t324WFloat(after)
			if !s.NetReturn.Known || !mark.Known {
				s.Status = "UNKNOWN_UNREPRESENTABLE"
				blocked = true
				break
			}
			s.EquityBefore = jlm04Value(before)
			s.EquityAfter = mark
			s.Status = "APPLIED"
			simple.Add(simple, net)
			groups[v.ContributionGroup].Add(groups[v.ContributionGroup], new(big.Rat).Sub(t324WRat(mark.Value), t324WRat(before)))
			appliedGroups[v.ContributionGroup] = true
			out.Applied++
			out.EquityPath = append(out.EquityPath, mark.Value)
			times = append(times, v.EndAt.UnixNano())
			if mark.Value <= 0 {
				out.FailureAt = t324EpTime(v.EndAt)
				s.Status = "INSOLVENT_STOP"
			}
		}
		out.Steps = append(out.Steps, s)
	}
	out.AppliedGroups = len(appliedGroups)
	// Reuse audited drawdown engine over positive marks; nonpositive failure is
	// a boundary it deliberately rejects. Extend by that one actual signed mark,
	// never by fictitious post-failure equity or an intraperiod trajectory.
	n := len(out.EquityPath)
	positiveN := n
	if out.FailureAt != nil {
		positiveN--
	}
	if n > 1 {
		d, e := T900x163AnalyzeDrawdownEpisodes(times[:positiveN], out.EquityPath[:positiveN])
		if e != nil {
			return bad()
		}
		out.ObservedMaxDrawdown = jlm04Value(d.MaxDepth)
		if out.FailureAt != nil {
			peak := out.EquityPath[0]
			for _, v := range out.EquityPath[:positiveN] {
				if v > peak {
					peak = v
				}
			}
			out.ObservedMaxDrawdown = t324WFloat(new(big.Rat).Quo(new(big.Rat).Sub(t324WRat(peak), t324WRat(out.EquityPath[n-1])), t324WRat(peak)))
		}
	}
	if out.FailureAt != nil {
		out.Status = "INSOLVENT_STOP"
	} else if !blocked && out.Applied == out.Expected {
		out.Status = "COMPLETE_SYNTHETIC_LEDGER"
	} else {
		return out, nil
	}
	end := out.EquityPath[n-1]
	out.TerminalWealth = jlm04Value(end)
	delta := new(big.Rat).Sub(t324WRat(end), t324WRat(p.InitialEquity))
	out.NetProfit = t324WFloat(delta)
	out.CompoundGrowth = t324WFloat(new(big.Rat).Quo(delta, t324WRat(p.InitialEquity)))
	out.SimpleSum = t324WFloat(simple)
	if out.FailureAt == nil {
		var contrib []PayoffContribution
		for _, id := range groupOrder {
			v := t324WFloat(groups[id])
			if !v.Known {
				return out, nil
			}
			contrib = append(contrib, PayoffContribution{ID: id, Value: v.Value})
		}
		concentration, e := PayoffConcentration(p.MoneyUnit, contrib, p.TopK)
		if e == nil {
			out.Contributions = contrib
			out.Concentration = &concentration
		}
	}
	return out, nil
}
