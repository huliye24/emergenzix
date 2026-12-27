package strategy

import (
	"errors"
	"math"
)

// KILSR06Loss implements supervised masked next‑token log‑kilsr06Softmax cross‑entropy.
// It operates on a batch of logits (batchSize x vocabSize), a slice of target
// class indices, and a corresponding mask slice indicating which token
// positions contribute to the loss. Positions where mask is false are
// considered padding and are excluded from both loss calculation and
// gradient.
//
// The function returns the mean loss over all valid tokens and a gradient
// matrix of the same shape as logits. Gradient entries corresponding to
// padded or masked positions are zero.
//
// Errors are returned for mismatched dimensions, non‑finite logits, or
// out‑of‑range target indices.
func KILSR06Loss(logits [][]float64, targets []int, mask [][]bool) (float64, [][]float64, error) {
	batchSize := len(logits)
	if batchSize == 0 {
		return 0, nil, errors.New("empty logits batch")
	}
	if len(targets) != batchSize {
		return 0, nil, errors.New("targets length does not match logits")
	}
	if len(mask) != batchSize {
		return 0, nil, errors.New("mask length does not match logits")
	}

	grad := make([][]float64, batchSize)
	var totalLoss float64
	var totalValid int

	for i := 0; i < batchSize; i++ {
		logitsRow := logits[i]
		if len(logitsRow) == 0 {
			return 0, nil, errors.New("empty logits row")
		}
		maskRow := mask[i]
		if len(maskRow) != len(logitsRow) {
			return 0, nil, errors.New("mask row length does not match logits")
		}
		target := targets[i]
		if target < 0 || target >= len(logitsRow) {
			return 0, nil, errors.New("target out of range")
		}

		// Compute stable log‑sum‑exp and exponentials for the row
		maxLogit := logitsRow[0]
		for _, v := range logitsRow[1:] {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return 0, nil, errors.New("non‑finite logits encountered")
			}
			if v > maxLogit {
				maxLogit = v
			}
		}
		exps := make([]float64, len(logitsRow))
		sumExp := 0.0
		for j, v := range logitsRow {
			exps[j] = math.Exp(v - maxLogit)
			sumExp += exps[j]
		}
		// logSumExp may be needed for loss computation, but we can use exps and sumExp

		lossExample := 0.0
		gradExample := make([]float64, len(logitsRow))
		for j, ok := range maskRow {
			if !ok {
				gradExample[j] = 0
				continue
			}
			totalValid++
			p := exps[j] / sumExp
			if j == target {
				lossExample += -math.Log(p)
				gradExample[j] = p - 1
			} else {
				gradExample[j] = p
			}
		}

		totalLoss += lossExample
		grad[i] = gradExample
	}

	if totalValid == 0 {
		return 0, nil, errors.New("no valid tokens for loss")
	}

	return totalLoss / float64(totalValid), grad, nil
}
