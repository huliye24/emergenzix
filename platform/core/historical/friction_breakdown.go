package historical

import "fmt"

// FrictionBreakdown holds gross PnL and itemised friction costs.
// All amounts are expressed in a unified integer unit.
// Prefixing with "Friction" keeps exported identifiers unique to the historical package.

type FrictionBreakdown struct {
	Gross         int
	Fees          int
	Funding       int
	ExecShortfall int
}

// NetAdvantage computes the paired net advantage: Gross – Funding – Fees – ExecShortfall.
func (f *FrictionBreakdown) NetAdvantage() int {
	if f == nil {
		panic("nil FrictionBreakdown")
	}
	return f.Gross - f.Funding - f.Fees - f.ExecShortfall
}

// Validate ensures the inputs satisfy the rules defined for historical friction calculation.
//   - If Gross is non‑zero, ExecShortfall must be zero.
func (f *FrictionBreakdown) Validate() error {
	if f == nil {
		return nil
	}
	if f.Gross != 0 && f.ExecShortfall != 0 {
		return fmt.Errorf("nonzero exec shortfall with nonzero gross: gross %d, shortfall %d", f.Gross, f.ExecShortfall)
	}
	return nil
}
