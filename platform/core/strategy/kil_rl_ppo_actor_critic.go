package strategy

import (
	"errors"
	"math"
)

// KILRL23LinearActorCritic implements a deterministic offline linear actor‑critic model.
//
// FeatureDim is the dimensionality of the input synthetic feature vector.
// ActionDim is the number of discrete actions that the policy logits cover.
//
// The model weights are initialized to ones.  The implementation is pure Go with
// no external dependencies or network activity.

type KILRL23LinearActorCritic struct {
	FeatureDim    int
	ActionDim     int
	PolicyWeights []float64 // size ActionDim * FeatureDim, row-major: PolicyWeights[a*FeatureDim+i]
	ValueWeights  []float64 // size FeatureDim
}

// NewKILRL23LinearActorCritic creates a new model with the given dimensions.
//
// The weights are set to the constant value 1.0 for every parameter.  The
// deterministic nature of this initialisation and the fixed weights make the
// model suitable for unit testing and synthetic data pipelines.
func NewKILRL23LinearActorCritic(featureDim, actionDim int) *KILRL23LinearActorCritic {
	pWeights := make([]float64, actionDim*featureDim)
	for i := range pWeights {
		pWeights[i] = 1.0
	}
	vWeights := make([]float64, featureDim)
	for i := range vWeights {
		vWeights[i] = 1.0
	}
	return &KILRL23LinearActorCritic{
		FeatureDim:    featureDim,
		ActionDim:     actionDim,
		PolicyWeights: pWeights,
		ValueWeights:  vWeights,
	}
}

// Forward produces policy logits and a scalar value for a single synthetic
// feature vector.  The mask is a slice of booleans indexed by action; a
// value of false marks that action as illegal.  Legal actions keep their
// logits, illegal actions are set to negative infinity.
// All inputs must have the expected dimension; otherwise an error is
// returned.
//
// The method does not modify the input slices.
func (m *KILRL23LinearActorCritic) Forward(features []float64, mask []bool) (logits []float64, value float64, err error) {
	if len(features) != m.FeatureDim {
		return nil, 0, errors.New("feature vector has wrong dimension")
	}
	if len(mask) != m.ActionDim {
		return nil, 0, errors.New("mask has wrong dimension")
	}
	// Validate weights.
	for _, w := range m.PolicyWeights {
		if math.IsNaN(w) || math.IsInf(w, 0) {
			return nil, 0, errors.New("policy weight contains non-finite value")
		}
	}
	for _, w := range m.ValueWeights {
		if math.IsNaN(w) || math.IsInf(w, 0) {
			return nil, 0, errors.New("value weight contains non-finite value")
		}
	}

	logits = make([]float64, m.ActionDim)
	for a := 0; a < m.ActionDim; a++ {
		if !mask[a] {
			logits[a] = math.Inf(-1)
			continue
		}
		sum := 0.0
		base := a * m.FeatureDim
		for i, f := range features {
			sum += f * m.PolicyWeights[base+i]
		}
		logits[a] = sum
	}

	val := 0.0
	for i, f := range features {
		val += f * m.ValueWeights[i]
	}
	return logits, val, nil
}

// Gradients computes gradients of the model parameters with respect to the
// supplied per‑action gradients of the logits dLogits and the scalar
// gradient dValue.  Illegal‑action logits are treated as zero – callers are
// expected to provide dLogits with zero for any mask‑false action.
//
// dLogits must have length equal to ActionDim.  dValue is a scalar.
//
// The method returns two slices containing gradients for every parameter in
// the same layout used by the model weights.  It does not modify the input
// slices and performs basic sanity checks on the dimensions and the finiteness
// of the data.
func (m *KILRL23LinearActorCritic) Gradients(features []float64, dLogits []float64, dValue float64) (gradPolicy []float64, gradValue []float64, err error) {
	if len(features) != m.FeatureDim {
		return nil, nil, errors.New("feature vector has wrong dimension")
	}
	if len(dLogits) != m.ActionDim {
		return nil, nil, errors.New("dLogits has wrong dimension")
	}
	// Validate finite data.
	for _, g := range dLogits {
		if math.IsNaN(g) || math.IsInf(g, 0) {
			return nil, nil, errors.New("dLogits contains non‑finite value")
		}
	}
	if math.IsNaN(dValue) || math.IsInf(dValue, 0) {
		return nil, nil, errors.New("dValue contains non‑finite value")
	}
	// Validate weights.
	for _, w := range m.PolicyWeights {
		if math.IsNaN(w) || math.IsInf(w, 0) {
			return nil, nil, errors.New("policy weight contains non‑finite value")
		}
	}
	for _, w := range m.ValueWeights {
		if math.IsNaN(w) || math.IsInf(w, 0) {
			return nil, nil, errors.New("value weight contains non‑finite value")
		}
	}

	gradPolicy = make([]float64, len(m.PolicyWeights))
	for a := 0; a < m.ActionDim; a++ {
		grad := dLogits[a]
		base := a * m.FeatureDim
		for i, f := range features {
			gradPolicy[base+i] = f * grad
		}
	}

	gradValue = make([]float64, m.FeatureDim)
	for i, f := range features {
		gradValue[i] = f * dValue
	}

	return gradPolicy, gradValue, nil
}
