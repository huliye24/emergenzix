package strategy

import (
	"fmt"
	"math"
)

// KILRL18ValueLoss computes a fixed‑target value regression loss for a lightweight critic.
//
// The objective is max((Vnew−target)^2, (Vold+clip(Vnew−Vold,±ε)−target)^2) / 2.
// If the clipped variant is chosen, the analytical gradient with respect to Vnew
// is (Vold+clip(Vnew−Vold,±ε)−target) * dclip/dVnew, which is zero when |Vnew−Vold|≥ε.
//
// It validates all inputs, returning an error if any value is NaN, infinite,
// or if the clipping epsilon is negative.
func KILRL18ValueLoss(target, oldValue, newValue, clip float64) (loss, grad float64, err error) {
	// sanity checks
	if math.IsNaN(target) || math.IsNaN(oldValue) || math.IsNaN(newValue) || math.IsNaN(clip) {
		return 0, 0, fmt.Errorf("NaN input")
	}
	if math.IsInf(target, 0) || math.IsInf(oldValue, 0) || math.IsInf(newValue, 0) || math.IsInf(clip, 0) {
		return 0, 0, fmt.Errorf("inf input")
	}
	if clip < 0 {
		return 0, 0, fmt.Errorf("clip must be non‑negative")
	}

	// Unclipped loss
	diffNewTarget := newValue - target
	lossUnclipped := 0.5 * diffNewTarget * diffNewTarget

	// Clipped loss
	diffNewOld := newValue - oldValue
	clamped := math.Max(math.Min(diffNewOld, clip), -clip)
	newClipped := oldValue + clamped
	diffClippedTarget := newClipped - target
	lossClipped := 0.5 * diffClippedTarget * diffClippedTarget

	// Choose the maximum loss
	if lossUnclipped >= lossClipped {
		loss = lossUnclipped
		grad = diffNewTarget
	} else {
		loss = lossClipped
		// gradient is non‑zero only if within clip
		if math.Abs(diffNewOld) < clip {
			grad = diffClippedTarget
		} else {
			grad = 0
		}
	}

	return loss, grad, nil
}
