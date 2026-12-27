package strategy

// KRAClassicC285 implements a lightweight low‑frequency decision
// engine that trades only when the expected profit after deducting a
// proportional exchange‑fee (costRate) exceeds a user‑defined
// profitability threshold.
//
// The implementation follows the conventions used throughout the
// repository – simple public methods and minimal internal state.
// It is deliberately deterministic to support unit testing without
// external dependencies.

import "fmt"

// KRAClassicC285 holds the parameters used for a decision.
type KRAClassicC285 struct {
	// ExpectedProfit is the gross profit the strategy anticipates
	// from the next execution cycle.
	ExpectedProfit float64
	// CostRate represents the exchange fee or slippage as a
	// decimal fraction.  For example, 0.02 equals 2 %.
	CostRate float64
	// Threshold is the minimum net profit required for a trade to
	// be considered acceptable.
	Threshold float64
}

// NewKRAClassicC285 constructs a new decision engine.
func NewKRAClassicC285(expectedProfit, costRate, threshold float64) *KRAClassicC285 {
	return &KRAClassicC285{ExpectedProfit: expectedProfit, CostRate: costRate, Threshold: threshold}
}

// Evaluate returns true when the expected profit after deducting the
// costRate is strictly greater than the supplied Threshold.
func (d *KRAClassicC285) Evaluate() bool {
	net := d.ExpectedProfit * (1 - d.CostRate)
	return net > d.Threshold
}

// NextPlan produces a deterministic plan string that can be used by
// downstream orchestration logic.  The string is intentionally simple
// to keep the tests fast and deterministic.
func (d *KRAClassicC285) NextPlan() string {
	if !d.Evaluate() {
		return "Hold"
	}
	return fmt.Sprintf("Trade net=%.2f", d.ExpectedProfit*(1-d.CostRate))
}

// ReasonForRejection exports a human‑readable explanation when
// Evaluate returns false.  It is useful for logging and for
// interactive debugging.
func (d *KRAClassicC285) ReasonForRejection() string {
	if d.ExpectedProfit <= 0 {
		return "non‑positive expected profit"
	}
	net := d.ExpectedProfit * (1 - d.CostRate)
	if net <= d.Threshold {
		return fmt.Sprintf("net profit %.2f below threshold %.2f", net, d.Threshold)
	}
	return "unknown rejection"
}

// End of file
