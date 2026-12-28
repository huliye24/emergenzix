package strategy

// KraClassicC104 models a simple floating profit margin scenario.
// It tracks equity and checks for a margin call when equity falls below
// the maintenance margin. The credit risk of using floating profit as
// collateral is exposed by reducing equity by the floating profit amount.
// The implementation is intentionally straightforward, enabling deterministic
// unit testing.

// FloatProfitMargin holds the current equity value and maintenance margin.
// It determines if a margin call is necessary based on current equity.
//
// The logic mirrors a simple maintenance margin check: when equity falls
// below the maintenance margin that signals a margin call.
//
// The previous version used a flag that persisted after recovery which
// caused the TestFloatProfitMargin_ProfitRecovery to fail.  The new
// implementation removes the flag and bases the result on the current
// equity, allowing the margin call to clear once equity rises.

type KRAC104FloatProfitMargin struct {
	equity            float64
	maintenanceMargin float64
}

// NewFloatProfitMargin creates a new FloatProfitMargin with the given initial
// equity and maintenance margin.
func KRAC104NewFloatProfitMargin(initialEquity, maintenance float64) *KRAC104FloatProfitMargin {
	return &KRAC104FloatProfitMargin{
		equity:            initialEquity,
		maintenanceMargin: maintenance,
	}
}

// ApplyFloatingProfit adjusts the equity by the given floating profit.
// A positive profit is treated as a collateral loss: equity is reduced by
// the profit amount. A negative profit increases equity.
func (f *KRAC104FloatProfitMargin) ApplyFloatingProfit(profit float64) {
	if f == nil {
		return
	}
	f.equity -= profit
}

// IsMarginCall returns true if the equity has fallen below the maintenance
// margin. The method now directly compares current equity to the maintenance
// value; it does not retain a persistent flag.
func (f *KRAC104FloatProfitMargin) IsMarginCall() bool {
	if f == nil {
		return false
	}
	return f.equity < f.maintenanceMargin
}

// Equity returns the current equity value.
func (f *KRAC104FloatProfitMargin) Equity() float64 {
	if f == nil {
		return 0
	}
	return f.equity
}
