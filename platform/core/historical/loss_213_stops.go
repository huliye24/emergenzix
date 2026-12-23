package historical

import (
	"fmt"
	"math"
)

// Loss213C4 encapsulates the stop‑trigger stop‑execution logic for a single
// position.  The struct keeps the raw numbers and exposes a deterministic
// calculation that can be used by the historical replay engine.
//
// The implementation follows the naming convention established by the
// surrounding strategy code.
//
//   TriggerPrice   – price at which the stop was deemed hit.
//   ExecutionPrice – actual trade execution price.
//   Qty            – quantity of the traded asset; magnitude only.
//   Side           – 1 for long, -1 for short.

// Loss213C4 encapsulates the stop‑trigger stop‑execution logic for a single
// position.

type Loss213C4 struct {
	TriggerPrice   float64
	ExecutionPrice float64
	Qty            float64
	Side           int
}

// NewLoss213C4 is a constructor that performs minimal validation.
func NewLoss213C4(trigger, exec, qty float64, side int) (*Loss213C4, error) {
	if side != 1 && side != -1 {
		return nil, fmt.Errorf("invalid side: %d", side)
	}
	if qty <= 0 {
		return nil, fmt.Errorf("invalid qty: %f", qty)
	}
	return &Loss213C4{TriggerPrice: trigger, ExecutionPrice: exec, Qty: qty, Side: side}, nil
}

// Loss returns the monetary impact of the slippage between the trigger and the
// actual execution.  For a long position the loss is positive when the
// execution price is higher than the trigger.  For a short position the sign
// is reversed accordingly.
func (r *Loss213C4) Loss() float64 {
	return float64(r.Side) * (r.ExecutionPrice - r.TriggerPrice) * r.Qty
}

// AbsLoss returns the absolute value of the loss.  The test cases use it to
// compare the magnitude irrespective of side.
func (r *Loss213C4) AbsLoss() float64 {
	return math.Abs(r.Loss())
}

// LossDetail provides a concise description of the outcome.
func (r *Loss213C4) LossDetail() string {
	loss := r.Loss()
	switch {
	case loss == 0:
		return "no slippage"
	case loss > 0:
		return "slippage loss"
	default:
		return "slippage gain"
	}
}
