package strategy

import (
	"errors"
	"math"
)

// KILRLPolicyGradient computes the REINFORCE policy gradient for a single
// timestep using legal-softmax probabilities. The function returns a vector of
// gradients of the loss −A·log π(a) with respect to the input logits.
//
// Parameters:
//
//	logits – raw policy logits for each action.
//	mask   – slice indicating which logits are legal (true=legal).
//	advantage – scalar advantage value A.
//	action – index of the action taken (must be legal).
//
// Returns:
//
//	gradients slice same length as logits, where illegal logits have zero
//	gradient. The sum of gradients over legal actions is zero.
//
// Errors are returned for malformed inputs: mismatched lengths, illegal
// action index, all actions masked, non‑finite logits, or non‑finite
// advantage.
func KILRL05KILRLPolicyGradient(logits []float64, mask []bool, advantage float64, action int) ([]float64, error) {
	if len(logits) != len(mask) {
		return nil, errors.New("logits and mask length mismatch")
	}
	n := len(logits)
	if n == 0 {
		return nil, errors.New("empty logits/mask")
	}
	if action < 0 || action >= n {
		return nil, errors.New("action index out of range")
	}
	if math.IsNaN(advantage) || math.IsInf(advantage, 0) {
		return nil, errors.New("non-finite advantage")
	}
	// Validate logits and compute max of legal ones
	legalCount := 0
	maxLogit := math.Inf(-1)
	for i, v := range logits {
		if !mask[i] {
			continue
		}
		legalCount++
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, errors.New("non-finite logit")
		}
		if v > maxLogit {
			maxLogit = v
		}
	}
	if legalCount == 0 {
		return nil, errors.New("no legal actions")
	}
	if !mask[action] {
		return nil, errors.New("chosen action is illegal")
	}

	// Compute softmax probabilities over legal actions
	probs := make([]float64, n)
	var sumExp float64
	for i, v := range logits {
		if !mask[i] {
			continue
		}
		expVal := math.Exp(v - maxLogit)
		probs[i] = expVal
		sumExp += expVal
	}
	// Normalise
	for i := range probs {
		if mask[i] {
			probs[i] /= sumExp
		}
	}

	// Compute gradients
	grads := make([]float64, n)
	for i := 0; i < n; i++ {
		if !mask[i] {
			continue
		}
		delta := 0.0
		if i == action {
			delta = 1.0
		}
		grads[i] = advantage * (probs[i] - delta)
	}

	return grads, nil
}
