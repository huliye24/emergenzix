package strategy

import "fmt"

// EconomicLedger records the financial outcome of a trading strategy.
// All amounts are expressed in the strategy's native currency and
// in the same metric scale (e.g., USD, BTC).  Negative values are
// considered invalid and will cause Validate to return an error.
// The struct intentionally contains only the fields needed for the
// KRA C297 assessment.
//
// The design follows the coding style of the repository: minimal
// dependencies, clean exported names, and straightforward
// functionality.
//
// See the tests in kra_classic_c297_test.go for usage examples.
//
// 2026-12-26
//
// NOTE: The file is generated for the offline diagnostic test and
// does not connect to live market data.

// EconomicLedger represents the amounts involved in a closed
// position or batch of trades.  The linear equation is:
//
//     netProfit = totalPay - assessmentFee - failureCost
//
// All fields are exported so caller code can construct instances
// directly.
//
// The struct methods provide validation and a profit calculation.
//
// Author: Codex.

type EconomicLedger struct {
    TotalPay      float64
    AssessmentFee float64
    FailureCost   float64
}

// NetProfit returns the net profit derived from the ledger.  It simply
// applies the linear equation.  No validation is performed here as
// validation is a separate concern; callers should invoke Validate
// before using the result.
func (l *EconomicLedger) NetProfit() float64 {
    return l.TotalPay - l.AssessmentFee - l.FailureCost
}

// Validate checks that all monetary amounts are non‑negative.  A
// negative amount would indicate a data integrity issue.  The function
// returns an error describing the first offending field.
func (l *EconomicLedger) Validate() error {
    if l.TotalPay < 0 {
        return fmt.Errorf("totalPay negative: %f", l.TotalPay)
    }
    if l.AssessmentFee < 0 {
        return fmt.Errorf("assessmentFee negative: %f", l.AssessmentFee)
    }
    if l.FailureCost < 0 {
        return fmt.Errorf("failureCost negative: %f", l.FailureCost)
    }
    return nil
}

// NewEconomicLedger constructs a ledger instance and validates the
// values.  The constructor is convenient in tests but is not used by
// the strategy runtime.  It returns an error if validation fails.
func NewEconomicLedger(total, fee, failure float64) (*EconomicLedger, error) {
    l := &EconomicLedger{TotalPay: total, AssessmentFee: fee, FailureCost: failure}
    if err := l.Validate(); err != nil {
        return nil, err
    }
    return l, nil
}

// ComputeNetProfit is a helper that validates an EconomicLedger
// and returns its net profit.  It is primarily exported for tests
// that build the ledger via a value rather than a pointer.
func ComputeNetProfit(l EconomicLedger) (float64, error) {
    if l.TotalPay < 0 {
        return 0, fmt.Errorf("totalPay negative: %f", l.TotalPay)
    }
    if l.AssessmentFee < 0 {
        return 0, fmt.Errorf("assessmentFee negative: %f", l.AssessmentFee)
    }
    if l.FailureCost < 0 {
        return 0, fmt.Errorf("failureCost negative: %f", l.FailureCost)
    }
    return l.TotalPay - l.AssessmentFee - l.FailureCost, nil
}
