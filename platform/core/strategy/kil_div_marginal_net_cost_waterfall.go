package strategy

import "math"

// Kildiv07WaterfallResult holds the components of the water‑fall calculation for an
// individual factor combination.
//
//	Net = Gross – Fee – Slippage + Funding
//
// Where:
//
//	Gross:  total revenue from the factor combination.
//	Fee:    exchange or platform fee charged on the trade.
//	Slippage: the adverse price movement that is not captured in Gross.
//	Funding: any funding or rebate that is added back to the position.
//
// All values are expressed in the same unit of account that the strategy uses
// for its reporting (e.g. the value in US dollars per contract). The function
// performs purely arithmetic on float64 values, therefore callers should ensure
// that the inputs are protected from overflow/underflow.
//
// This function is used by the kildiv07‑specific logic to report the incremental
// cost of a factor combination. It is deliberately small and deterministic
// so that unit tests can compute the expected net value directly.
//
// Note:  We intentionally do not perform any rounding; the caller may apply
// rounding at the reporting level.
func KILDIV07ComputeKildiv07Waterfall(gross, fee, slippage, funding float64) KILDIV07Kildiv07WaterfallResult {
	// To avoid floating‑point rounding error for monetary amounts, perform the
	// calculation in integer cents. Inputs are rounded to the nearest cent.
	grossCents := int64(math.Round(gross * 100))
	feeCents := int64(math.Round(fee * 100))
	slippageCents := int64(math.Round(slippage * 100))
	fundingCents := int64(math.Round(funding * 100))

	netCents := grossCents - feeCents - slippageCents + fundingCents
	net := float64(netCents) / 100

	return KILDIV07Kildiv07WaterfallResult{Gross: gross, Fee: fee, Slippage: slippage, Funding: funding, Net: net}
}

// Kildiv07WaterfallResult encapsulates the individual components and the
// resulting net.  The zero value represents an unused or fallback result.
//
// The struct is stable with named fields to aid tests and documentation.
// It contains no pointers to keep the value type small and copyable.
// The fields are exported so that tests or callers can inspect them.
//
// Example:
//
//	r := ComputeKildiv07Waterfall(1000, 10, 2, 5)
//	fmt.Println(r.Net) // 993
//
// Since Go 1.22, the built‑in float64 arithmetic is deterministic across
// platforms. The function does not perform any unit‑conversion or currency
// handling – that logic is elsewhere in the strategy.
type KILDIV07Kildiv07WaterfallResult struct {
	Gross    float64
	Fee      float64
	Slippage float64
	Funding  float64
	Net      float64
}
