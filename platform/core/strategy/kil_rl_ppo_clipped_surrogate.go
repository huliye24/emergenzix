//go:build go1.22

package strategy

import (
	"errors"
	"math"
)

// KILRL17ClippedSurrogateObjective computes the PPO clipped surrogate objective
// for a single action step. It returns the value that should be maximized.
// logNew and logOld are the log‑probabilities of the new and old policies.
// advantage is the advantage estimate for the action.
// epsilon must be positive and defines the clipping range [1-ε, 1+ε].
func KILRL17ClippedSurrogateObjective(logNew, logOld, advantage, epsilon float64) (float64, error) {
	if !kilrl17IsFinite(logNew) || !kilrl17IsFinite(logOld) {
		return 0, errors.New("non‑finite log probability")
	}
	if epsilon <= 0 {
		return 0, errors.New("invalid epsilon")
	}
	diff := logNew - logOld
	if diff > 700 || diff < -700 { // avoid overflow of exp
		return 0, errors.New("ratio overflow")
	}
	rho := math.Exp(diff)
	if !kilrl17IsFinite(rho) || rho <= 0 {
		return 0, errors.New("ratio not finite")
	}
	lower := 1.0 - epsilon
	upper := 1.0 + epsilon
	clamped := rho
	if rho < lower {
		clamped = lower
	} else if rho > upper {
		clamped = upper
	}
	return math.Min(rho*advantage, clamped*advantage), nil
}

// KILRL17ClippedSurrogateDerivative returns the derivative of the clipped
// surrogate objective with respect to the new policy log probability.
// The derivative follows a deterministic convention: it is advantage * rho
// when the objective uses the unclipped term, otherwise it is zero.
func KILRL17ClippedSurrogateDerivative(logNew, logOld, advantage, epsilon float64) (float64, error) {
	if !kilrl17IsFinite(logNew) || !kilrl17IsFinite(logOld) {
		return 0, errors.New("non‑finite log probability")
	}
	if epsilon <= 0 {
		return 0, errors.New("invalid epsilon")
	}
	diff := logNew - logOld
	if diff > 700 || diff < -700 {
		return 0, errors.New("ratio overflow")
	}
	rho := math.Exp(diff)
	if !kilrl17IsFinite(rho) || rho <= 0 {
		return 0, errors.New("ratio not finite")
	}
	lower := 1.0 - epsilon
	upper := 1.0 + epsilon

	if advantage == 0 {
		return 0, nil
	}

	// Determine whether the derivative is non‑zero.
	// For positive advantage, the unclipped term dominates when rho < upper.
	if advantage > 0 {
		if rho < upper {
			return advantage * rho, nil
		}
		return 0, nil
	}
	// advantage < 0
	if rho < lower {
		return 0, nil
	}
	if rho == upper {
		return 0, nil
	}
	return advantage * rho, nil
}

// kilrl17IsFinite reports whether x is a finite floating-point number (not INF or NaN).
func kilrl17IsFinite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}
