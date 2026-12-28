package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
)

const C106MaxSlots = 4096
const C106MaxAtoms int64 = 1000000000000

type C106Identity struct{ Scope, DatasetSHA, WorldSHA, CostSHA, Unit, TimeUnit string }
type C106Plan struct {
	Identity                                                                                               C106Identity
	FrozenAt, FirstEnd, Step, Cutoff, InitialEquity, InitialNotional, CeilingNumerator, CeilingDenominator int64
	Count                                                                                                  int
}
type C106Receipt struct {
	Identity                                                                                     C106Identity
	PlanSHA, Arm                                                                                 string
	End, AvailableAt, EquityAtoms, GrossNotionalAtoms, FeeAtoms, FundingCostAtoms, SlippageAtoms int64
	Known                                                                                        bool
}
type C106Mark struct {
	End, AvailableAt, EquityAtoms, GrossNotionalAtoms, TotalCostAtoms int64
	Status, Leverage, DriftFromInitial                                string
	Known, CeilingBreached                                            bool
}
type C106ArmReport struct {
	Arm, InitialLeverage, MaxLeverage, MaxPositiveDrift                       string
	Expected, Due, NotDue, Known, Missing, NonpositiveEquity, CeilingBreaches int
	TotalVisibleCostAtoms, MaxCheckpointDrawdownAtoms                         int64
	FullCoverage                                                              bool
	Rows                                                                      []C106Mark
}
type C106Report struct {
	Scope, PlanSHA, Status                                                         string
	ExpectedSlots, DueSlots, MatchedPositiveEquitySlots, ContractionAboveUnbounded int
	Arms                                                                           [3]C106ArmReport
	ActualVerified, TradingPermitted                                               bool
}

func c106SHA(s string) bool {
	if len(s) != 64 {
		return false
	}
	b, e := hex.DecodeString(s)
	return e == nil && hex.EncodeToString(b) == s && s != "0000000000000000000000000000000000000000000000000000000000000000"
}
func c106Arm(s string) int {
	switch s {
	case "FIXED_CONSTRAINT":
		return 0
	case "UNCONSTRAINED_STRESS":
		return 1
	case "CONTRACTED_CONTROL":
		return 2
	}
	return -1
}
func C106PlanSHA(p C106Plan) string {
	v := p.Identity
	if v.Scope != "SYNTHETIC_STRESS_ONLY" || !c106SHA(v.DatasetSHA) || !c106SHA(v.WorldSHA) || !c106SHA(v.CostSHA) || v.Unit != "ABSTRACT_CASH_ATOMS" || v.TimeUnit != "UTC_UNIX_MS" || p.FrozenAt <= 0 || p.FirstEnd <= p.FrozenAt || p.Step <= 0 || p.Count < 1 || p.Count > C106MaxSlots || int64(p.Count-1) > (math.MaxInt64-p.FirstEnd)/p.Step || p.Cutoff < p.FrozenAt || p.InitialEquity <= 0 || p.InitialEquity > C106MaxAtoms || p.InitialNotional < 0 || p.InitialNotional > C106MaxAtoms || p.CeilingNumerator <= 0 || p.CeilingNumerator > C106MaxAtoms || p.CeilingDenominator <= 0 || p.CeilingDenominator > C106MaxAtoms {
		return ""
	}
	p.Cutoff = 0
	b, _ := json.Marshal(p)
	h := sha256.Sum256(append([]byte("C106-plan-v1\x00"), b...))
	return hex.EncodeToString(h[:])
}
func c106CostOK(x int64) bool { return x >= 0 && x <= C106MaxAtoms }

// C106Audit compares caller-declared hypothetical mark snapshots (net
// equity already includes caller costs) on one frozen world/grid and common
// initial state. It measures effective gross exposure/equity, not entry
// multipliers. Labels fixed/unconstrained/contracted are descriptive:
// violations are retained, never enforced or translated into size or orders.
// Costs are supplied nonnegative adverse atoms per event, not actual fills.
func C106Audit(p C106Plan, receipts []C106Receipt) (C106Report, error) {
	bad := func() (C106Report, error) {
		return C106Report{}, fmt.Errorf("invalid frozen synthetic C106 pressure evidence")
	}
	sha := C106PlanSHA(p)
	if sha == "" || len(receipts) > 6*C106MaxSlots {
		return bad()
	}
	last := p.FirstEnd + int64(p.Count-1)*p.Step
	by := map[[2]int]C106Receipt{}
	for _, v := range receipts {
		if v.AvailableAt > p.Cutoff {
			continue
		}
		arm := c106Arm(v.Arm)
		if arm < 0 || v.PlanSHA != sha || v.Identity != p.Identity || v.End < p.FirstEnd || v.End > last || (v.End-p.FirstEnd)%p.Step != 0 {
			return bad()
		}
		if !v.Known && v.AvailableAt == 0 {
			if v.EquityAtoms != 0 || v.GrossNotionalAtoms != 0 || v.FeeAtoms != 0 || v.FundingCostAtoms != 0 || v.SlippageAtoms != 0 {
				return bad()
			}
			continue
		}
		if !v.Known || v.AvailableAt < v.End || v.EquityAtoms < -C106MaxAtoms || v.EquityAtoms > C106MaxAtoms || v.GrossNotionalAtoms < 0 || v.GrossNotionalAtoms > C106MaxAtoms || !c106CostOK(v.FeeAtoms) || !c106CostOK(v.FundingCostAtoms) || !c106CostOK(v.SlippageAtoms) {
			return bad()
		}
		key := [2]int{arm, int((v.End - p.FirstEnd) / p.Step)}
		if _, ok := by[key]; ok {
			return bad()
		}
		by[key] = v
	}
	r := C106Report{Scope: "SYNTHETIC_LEVERAGE_PRESSURE_DIAGNOSTIC_NO_ACTION", PlanSHA: sha, Status: "HOLD_INCOMPLETE_OR_NONPOSITIVE_EQUITY", ExpectedSlots: p.Count}
	initial := big.NewRat(p.InitialNotional, p.InitialEquity)
	ceiling := big.NewRat(p.CeilingNumerator, p.CeilingDenominator)
	maxs := [3]*big.Rat{new(big.Rat).Set(initial), new(big.Rat).Set(initial), new(big.Rat).Set(initial)}
	drifts := [3]*big.Rat{new(big.Rat), new(big.Rat), new(big.Rat)}
	peaks := [3]int64{p.InitialEquity, p.InitialEquity, p.InitialEquity}
	for i, id := range []string{"FIXED_CONSTRAINT", "UNCONSTRAINED_STRESS", "CONTRACTED_CONTROL"} {
		r.Arms[i] = C106ArmReport{Arm: id, InitialLeverage: initial.RatString(), Expected: p.Count}
	}
	for j := 0; j < p.Count; j++ {
		at := p.FirstEnd + int64(j)*p.Step
		if at > p.Cutoff {
			for i := range r.Arms {
				a := &r.Arms[i]
				a.NotDue++
				a.Rows = append(a.Rows, C106Mark{End: at, Status: "NOT_DUE"})
			}
			continue
		}
		r.DueSlots++
		matched := true
		for i := range r.Arms {
			a := &r.Arms[i]
			a.Due++
			m := C106Mark{End: at, Status: "UNKNOWN_MISSING"}
			v, ok := by[[2]int{i, j}]
			if !ok {
				a.Missing++
				matched = false
				a.Rows = append(a.Rows, m)
				continue
			}
			m.AvailableAt = v.AvailableAt
			m.EquityAtoms = v.EquityAtoms
			m.GrossNotionalAtoms = v.GrossNotionalAtoms
			m.TotalCostAtoms = v.FeeAtoms + v.FundingCostAtoms + v.SlippageAtoms
			a.TotalVisibleCostAtoms += m.TotalCostAtoms
			if v.EquityAtoms > peaks[i] {
				peaks[i] = v.EquityAtoms
			}
			if peaks[i]-v.EquityAtoms > a.MaxCheckpointDrawdownAtoms {
				a.MaxCheckpointDrawdownAtoms = peaks[i] - v.EquityAtoms
			}
			if v.EquityAtoms <= 0 {
				m.Status = "UNKNOWN_NONPOSITIVE_EQUITY"
				a.NonpositiveEquity++
				matched = false
				a.Rows = append(a.Rows, m)
				continue
			}
			lev := big.NewRat(v.GrossNotionalAtoms, v.EquityAtoms)
			drift := new(big.Rat).Sub(lev, initial)
			m.Known = true
			m.Status = "KNOWN_SYNTHETIC_LEVERAGE"
			m.Leverage = lev.RatString()
			m.DriftFromInitial = drift.RatString()
			a.Known++
			if lev.Cmp(maxs[i]) > 0 {
				maxs[i] = new(big.Rat).Set(lev)
			}
			if drift.Cmp(drifts[i]) > 0 {
				drifts[i] = new(big.Rat).Set(drift)
			}
			if lev.Cmp(ceiling) > 0 {
				m.CeilingBreached = true
				a.CeilingBreaches++
			}
			a.Rows = append(a.Rows, m)
		}
		if matched {
			r.MatchedPositiveEquitySlots++
			if by[[2]int{2, j}].GrossNotionalAtoms > by[[2]int{1, j}].GrossNotionalAtoms {
				r.ContractionAboveUnbounded++
			}
		}
	}
	complete := true
	for i := range r.Arms {
		a := &r.Arms[i]
		a.MaxLeverage = maxs[i].RatString()
		a.MaxPositiveDrift = drifts[i].RatString()
		a.FullCoverage = a.Known == p.Count
		complete = complete && a.FullCoverage
	}
	if complete {
		r.Status = "COMPLETE_SYNTHETIC_PRESSURE_COMPARISON"
	}
	return r, nil
}
