package historical

import (
	"fmt"
	"math"
)

// Loss213C6 captures the stop‑trigger and execution logic for a single
// position, but incorporates a flag indicating whether a decision fork has
// already occurred.  If Forked is true the actual execution price is
// ignored and the resulting loss is zero.
//
//   TriggerPrice   – price at which the stop was deemed hit.
//   ExecutionPrice – actual trade execution price.
//   Qty            – quantity of the traded asset; magnitude only.
//   Side           – 1 for long, -1 for short.
//   Forked         – true once the first decision fork has happened.

type Loss213C6 struct {
	TriggerPrice   float64
	ExecutionPrice float64
	Qty            float64
	Side           int
	Forked         bool
}

// NewLoss213C6 constructs a Loss213C6.  Validation ensures the side is
// either +1 or -1 and the quantity is positive.
func NewLoss213C6(trigger, exec, qty float64, side int, forked bool) (*Loss213C6, error) {
	if side != 1 && side != -1 {
		return nil, fmt.Errorf("invalid side: %d", side)
	}
	if qty <= 0 {
		return nil, fmt.Errorf("invalid qty: %f", qty)
	}
	return &Loss213C6{TriggerPrice: trigger, ExecutionPrice: exec, Qty: qty, Side: side, Forked: forked}, nil
}

// Loss returns the monetary impact of the slippage between the trigger and the
// actual execution.  If Forked is true the loss is reported as zero to
// reflect that the execution is no longer used.
func (r *Loss213C6) Loss() float64 {
	if r.Forked {
		return 0
	}
	return float64(r.Side) * (r.ExecutionPrice - r.TriggerPrice) * r.Qty
}

// AbsLoss returns the absolute value of the loss.
func (r *Loss213C6) AbsLoss() float64 {
	return math.Abs(r.Loss())
}

// LossDetail provides a concise description of the outcome.
func (r *Loss213C6) LossDetail() string {
	loss := r.Loss()
	if r.Forked {
		return "post‑fork zero loss"
	}
	switch {
	case loss == 0:
		return "no slippage"
	case loss > 0:
		return "slippage loss"
	default:
		return "slippage gain"
	}
}
