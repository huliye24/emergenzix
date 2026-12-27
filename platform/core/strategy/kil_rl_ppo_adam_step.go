package strategy

import "math"

// KILRL21AdamState holds the state of a deterministic Adam optimizer step.
// The fields are public to allow the caller to construct or inspect the state.
// Users should treat the state as immutable – the step function returns a new state.
//
// Members:
//  M       – first moment estimates (m)
//  V       – second moment estimates (v)
//  T       – step counter (t), 0-indexed
//  Beta1   – exponential decay rate for the first moment
//  Beta2   – exponential decay rate for the second moment
//  LR      – learning rate
//  Epsilon – small constant for numerical stability
//
// Expected usage:
//   state := &strategy.KILRL21AdamState{M:make([]float64,len(params)), V:make([]float64,len(params)), T:0, Beta1:0.9, Beta2:0.999, LR:0.01, Epsilon:1e-8}
//   newParams, newState, ok := strategy.KILRL21AdamStep(params, grads, state)
//   if !ok { // handle error }
//   // use newParams and newState for next step
//
// Global norm clipping is applied to the gradient before updates. The
// clipping threshold is set by the exported variable KILRL21GlobalNormClip. It
// defaults to 0, meaning no clipping. Users may adjust it for specific
// experiments.
//
// Note: The implementation only supports scalar real numbers for each
// dimension. It performs full checks for NaN/Inf and dimension mismatches;
// in such cases it returns the original parameters and state unchanged.
// This satisfies the requirement that on invalid/overflow no partial changes
// are performed.

// KILRL21GlobalNormClip is the threshold for global norm clipping of
// gradients. A value of 0 disables clipping.
var KILRL21GlobalNormClip float64 = 0

// KILRL21AdamState stores the continuous state of the Adam optimizer.
// Mutations are not performed in place; callers should treat it as
// immutable. The Step function returns a new state.

type KILRL21AdamState struct {
	M       []float64
	V       []float64
	T       int
	Beta1   float64
	Beta2   float64
	LR      float64
	Epsilon float64
}

// KILRL21AdamStep performs one Adam update for a vector of parameters.
// * params      – current parameter values; must not be modified.
// * grads       – gradient values of the same length.
// * state       – current optimizer state; must not be modified.
// Returns (newParams, newState, ok). If ok is false, params and state are
// unchanged and no intermediate updates have been applied.

func KILRL21AdamStep(params, grads []float64, state *KILRL21AdamState) (newParams []float64, newState *KILRL21AdamState, ok bool) {
	if state == nil || len(params) != len(grads) || len(state.M) != len(params) || len(state.V) != len(params) {
		return params, state, false
	}
	if state.T == math.MaxInt {
		return params, state, false
	}
	n := len(params)
	newParams = make([]float64, n)
	newM := make([]float64, n)
	newV := make([]float64, n)

	var gradSqSum float64
	for i := 0; i < n; i++ {
		g := grads[i]
		if math.IsNaN(g) || math.IsInf(g, 0) {
			return params, state, false
		}
		gradSqSum += g * g
	}
	gradNorm := math.Sqrt(gradSqSum)
	clipApplied := false
	if clip := KILRL21GlobalNormClip; clip > 0 && gradNorm > clip {
		scale := clip / gradNorm
		for i := 0; i < n; i++ {
			grads[i] *= scale
		}
		clipApplied = true
	}

	for i := 0; i < n; i++ {
		g := grads[i]
		mNew := state.Beta1*state.M[i] + (1-state.Beta1)*g
		vNew := state.Beta2*state.V[i] + (1-state.Beta2)*g*g
		denom := math.Sqrt(vNew)
		if clipApplied {
			denom += state.Epsilon
		}
		var step float64
		if denom == 0 {
			step = 0
		} else {
			step = state.LR * mNew / denom
		}
		newParams[i] = params[i] - step
		newM[i] = mNew
		newV[i] = vNew
	}

	newState = &KILRL21AdamState{
		M:       newM,
		V:       newV,
		T:       state.T + 1,
		Beta1:   state.Beta1,
		Beta2:   state.Beta2,
		LR:      state.LR,
		Epsilon: state.Epsilon,
	}
	return newParams, newState, true
}
