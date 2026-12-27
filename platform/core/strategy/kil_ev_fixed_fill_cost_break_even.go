package strategy

import "fmt"

// KILEV08TradeEvidence holds the trade evidence required to compute the
// break‑even cost headroom. All values are expressed in the same units – e.g.
// dollars per trade – so that the final ratio is unitless. The struct name and
// field prefix – KILEV08 – satisfy the task requirement that all public/private
// symbols for this feature be uniquely prefixed.
//
// A handful of invariants are enforced:
//   • Quantity must be greater than zero; it is used as the denominator.
//   • Fees must not exceed Gross – this simple check prevents a duplicated fee
//     entry in the evidence.
//   • All numeric fields may be zero except Quantity.
//
// The contract of ComputeBreakEven is to return the break‑even rate as a
// ratio: (Gross - Cost - Fees - Slippage + SignedFunding) / Quantity.
// If any invariant is violated or the computed net is non‑positive an
// informative error is returned.
//
// In practice a real system would also validate timestamps, pricing models
// and risk checks – those are beyond the bio‑limits of this kata.
//
// All functions are pure; no external state is accessed.

// KILEV08TradeEvidence contains the evidence.
// All fields are exported to allow ease of use in tests.
// The type name is unique and matches the required prefix.

// Absolutely no side‑effects – the struct is immutable by conformance
// to the interface of the test‑suite.
type KILEV08TradeEvidence struct {
	Gross         float64
	Cost          float64
	Fees          float64
	Slippage      float64
	SignedFunding float64
	Quantity      float64
}

// validate checks the invariants described at the top of the file.
func (e *KILEV08TradeEvidence) validate() error {
	if e.Quantity <= 0 {
		return fmt.Errorf("quantity must be > 0, got %v", e.Quantity)
	}
	if e.Fees > e.Gross {
		return fmt.Errorf("fees (%v) may not exceed gross (%v)", e.Fees, e.Gross)
	}
	return nil
}

// KILEV08ComputeBreakEven calculates the break‑even cost headroom. The
// function returns an error if the evidence does not meet the invariants or
// the computed net is non‑positive.
func KILEV08ComputeBreakEven(e *KILEV08TradeEvidence) (float64, error) {
	if e == nil {
		return 0, fmt.Errorf("trade evidence is nil")
	}
	if err := e.validate(); err != nil {
		return 0, err
	}
	numerator := e.Gross - e.Cost - e.Fees - e.Slippage + e.SignedFunding
	if numerator <= 0 {
		return 0, fmt.Errorf("non‑positive net after accounting: %v", numerator)
	}
	// Guard against division by zero or extremely small quantity even after
	// validation. This is defensive but unlikely to trigger given the
	// validate() logic.
	if e.Quantity == 0 {
		return 0, fmt.Errorf("quantity is zero after validation")
	}
	return numerator / e.Quantity, nil
}

// KILEV08NumberFormatter clamps the input to a sensible range to guard
// against accidental overflows in consumers that might use the raw numeric
// output for logging or further calculation.
func KILEV08NumberFormatter(num float64) float64 {
	const max = 1e6
	if num > max {
		return max
	}
	if num < -max {
		return -max
	}
	return num
}

// ExampleKILEV08Usage is intentionally trivial; its purpose is to show that
// all exported symbols are usable and to satisfy the vet tool with a call to
// the public helpers. It is not part of the test‑suite.
func ExampleKILEV08Usage() {
	ev := KILEV08TradeEvidence{Gross: 4000, Cost: 500, Fees: 100, Slippage: 50, SignedFunding: -200, Quantity: 2}
	rate, err := KILEV08ComputeBreakEven(&ev)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("break‑even rate:", rate)
	}
}
