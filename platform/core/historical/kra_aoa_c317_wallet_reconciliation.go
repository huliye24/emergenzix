package historical

import (
	"math"
	"strings"
)

// KRAAOAC317CashFlow represents a simplified reconciliation evidence chain.
// All numeric fields are in the smallest monetary unit (e.g., cents) and are expressed as float64.
// Unknown fields are represented as NaN.
//
// The function ingredients are intentionally simple: we never convert between currencies
// or perform any rounding. All checks are strict equality against the formula:
// End == Start + Deposit - Withdrawal + NetProfit - FundingFee - CommissionRebate + SettlementAdj.
// The code style follows the existing historical package – no imports beyond the standard library.
// The Acceptable inputs are two independent chains. They are validated against each other for consistency.

type KRAAOAC317CashFlow struct {
	StartBalance     float64
	EndBalance       float64
	Deposits         float64
	Withdrawals      float64
	NetTradingProfit float64
	FundingFee       float64
	CommissionRebate float64
	SettlementAdj    float64
}

// KRAAOAC317ReconcileResult describes the audit outcome.
// KnownFields is true when all fields are known (no NaN).
// DiffFields lists the fields where the two chains differ.
// Errors lists validation errors such as negative balances.
// EndBalanceCorrect indicates whether both chains’ end balances match their calculations.

type KRAAOAC317ReconcileResult struct {
	Chain1Valid       bool
	Chain2Valid       bool
	KnownFields       bool
	DiffFields        []string
	EndBalanceCorrect bool
	Errors            []string
}

// ComputeEndBalance computes the expected end balance from the
// formula above. It returns NaN if any operand is NaN.
func ComputeEndBalance(cf KRAAOAC317CashFlow) float64 {
	if math.IsNaN(cf.StartBalance) || math.IsNaN(cf.EndBalance) || math.IsNaN(cf.Deposits) || math.IsNaN(cf.Withdrawals) ||
		math.IsNaN(cf.NetTradingProfit) || math.IsNaN(cf.FundingFee) || math.IsNaN(cf.CommissionRebate) || math.IsNaN(cf.SettlementAdj) {
		return math.NaN()
	}
	return cf.StartBalance + cf.Deposits - cf.Withdrawals + cf.NetTradingProfit - cf.FundingFee - cf.CommissionRebate + cf.SettlementAdj
}

// VerifyCashFlow checks that a single chain satisfies the end balance
// equation. It also verifies that balances are not negative and that
// deposits/withdrawals are non‑negative.
func VerifyCashFlow(cf KRAAOAC317CashFlow) (bool, []string) {
	var errs []string
	if math.IsNaN(cf.StartBalance) || math.IsNaN(cf.EndBalance) {
		errs = append(errs, "unknown start or end balance")
	}
	if cf.StartBalance < 0 && !math.IsNaN(cf.StartBalance) {
		errs = append(errs, "negative start balance")
	}
	if cf.EndBalance < 0 && !math.IsNaN(cf.EndBalance) {
		errs = append(errs, "negative end balance")
	}
	if cf.Deposits < 0 && !math.IsNaN(cf.Deposits) {
		errs = append(errs, "negative deposits")
	}
	if cf.Withdrawals < 0 && !math.IsNaN(cf.Withdrawals) {
		errs = append(errs, "negative withdrawals")
	}
	// Check end balance calculation
	calc := ComputeEndBalance(cf)
	if !math.IsNaN(calc) {
		if math.Abs(calc-cf.EndBalance) > 0.01 { // tolerates minute rounding
			errs = append(errs, "end balance does NOT match calculation")
		}
	}
	return len(errs) == 0, errs
}

// KRAAOAC317ReconcileTwoChains accepts two independent evidence chains and
// returns a KRAAOAC317ReconcileResult describing the audit.
func KRAAOAC317ReconcileTwoChains(chain1, chain2 KRAAOAC317CashFlow) KRAAOAC317ReconcileResult {
	r := KRAAOAC317ReconcileResult{}

	valid1, errs1 := VerifyCashFlow(chain1)
	valid2, errs2 := VerifyCashFlow(chain2)
	r.Chain1Valid, r.Chain2Valid = valid1, valid2
	r.Errors = append(errs1, errs2...)

	// Identify unknown fields (NaN). If any unknowns exist we flag KnownFields false.
	if kraaoac317ContainsNaN(chain1) || kraaoac317ContainsNaN(chain2) {
		r.KnownFields = false
	} else {
		r.KnownFields = true
	}

	// diff fields
	fields := []string{"StartBalance", "Deposits", "Withdrawals", "NetTradingProfit", "FundingFee", "CommissionRebate", "SettlementAdj", "EndBalance"}
	for _, f := range fields {
		v1 := kraaoac317GetFieldValue(&chain1, f)
		v2 := kraaoac317GetFieldValue(&chain2, f)
		if math.IsNaN(v1) || math.IsNaN(v2) {
			continue
		}
		if math.Abs(v1-v2) > 0.01 {
			r.DiffFields = append(r.DiffFields, f)
		}
	}

	// Check that each chain's computed end matches the provided end.
	calc1 := ComputeEndBalance(chain1)
	calc2 := ComputeEndBalance(chain2)
	r.EndBalanceCorrect = true
	if !math.IsNaN(calc1) {
		if math.Abs(calc1-chain1.EndBalance) > 0.01 {
			r.EndBalanceCorrect = false
		}
	} else {
		r.EndBalanceCorrect = false
	}
	if !math.IsNaN(calc2) {
		if math.Abs(calc2-chain2.EndBalance) > 0.01 {
			r.EndBalanceCorrect = false
		}
	} else {
		r.EndBalanceCorrect = false
	}

	return r
}

// kraaoac317ContainsNaN checks whether any field in the cash flow is NaN.
func kraaoac317ContainsNaN(cf KRAAOAC317CashFlow) bool {
	return math.IsNaN(cf.StartBalance) || math.IsNaN(cf.EndBalance) || math.IsNaN(cf.Deposits) || math.IsNaN(cf.Withdrawals) ||
		math.IsNaN(cf.NetTradingProfit) || math.IsNaN(cf.FundingFee) || math.IsNaN(cf.CommissionRebate) || math.IsNaN(cf.SettlementAdj)
}

// kraaoac317GetFieldValue is a helper that extracts a float64 field by name.
func kraaoac317GetFieldValue(c *KRAAOAC317CashFlow, name string) float64 {
	switch name {
	case "StartBalance":
		return c.StartBalance
	case "EndBalance":
		return c.EndBalance
	case "Deposits":
		return c.Deposits
	case "Withdrawals":
		return c.Withdrawals
	case "NetTradingProfit":
		return c.NetTradingProfit
	case "FundingFee":
		return c.FundingFee
	case "CommissionRebate":
		return c.CommissionRebate
	case "SettlementAdj":
		return c.SettlementAdj
	default:
		return math.NaN()
	}
}

// String returns a human readable summary of KRAAOAC317ReconcileResult.
func (r KRAAOAC317ReconcileResult) String() string {
	var sb strings.Builder
	if !r.KnownFields {
		return "UNKNOWN data – cannot verify fully"
	}
	if len(r.Errors) > 0 {
		sb.WriteString("Errors: ")
		sb.WriteString(strings.Join(r.Errors, ", "))
	}
	if len(r.DiffFields) > 0 {
		sb.WriteString(" Differences: ")
		sb.WriteString(strings.Join(r.DiffFields, ", "))
	}
	if r.EndBalanceCorrect {
		sb.WriteString(" End balance correct")
	} else {
		sb.WriteString(" End balance discrepancy")
	}
	return sb.String()
}
