package strategy

import (
	"errors"
	"math"
	"sort"
)

// KILMT12Target represents a supervised training target for a single action.
// Policy is the probability mass assigned to this action. Value is the
// supervised value target; if unknown, Value is zero.
type KILMT12Target struct {
	Policy float64
	Value  float64
}

// KILMT12ErrAllZeroVisits is returned when all provided visit counts are zero.
var KILMT12ErrAllZeroVisits = errors.New("all visit counts are zero")

// KILMT12CreateTrainingTargets generates supervised policy and value targets from
// frozen root visit counts and evaluated returns.  The function is deterministic
// and exhaustive over the provided data.  For a temperature of zero the
// policy is deterministic argmax: the first action in lexical order with the
// highest visit count receives probability 1.0 and all others 0.0.  For
// temperature > 0, a soft‑max over the logarithm of visit counts is used to
// compute a stable, normalized probability distribution.  Actions with zero
// visits receive a probability of 0.0.
//
// Returned targets map preserves the action keys of the input visits map.
// Values are taken from the returns map; missing values are reported as
// zero.  The input maps are never modified.
func KILMT12CreateTrainingTargets(visits map[string]int, returns map[string]float64, temp float64) (map[string]KILMT12Target, error) {
	if len(visits) == 0 {
		return nil, KILMT12ErrAllZeroVisits
	}

	// Sum the visit counts to detect the all‑zero case.
	totalVisits := 0
	for _, c := range visits {
		totalVisits += c
	}
	if totalVisits == 0 {
		return nil, KILMT12ErrAllZeroVisits
	}

	// Sort keys for deterministic ordering.
	keys := make([]string, 0, len(visits))
	for k := range visits {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Compute weights.
	weights := make([]float64, len(keys))
	for i, k := range keys {
		v := visits[k]
		if v <= 0 {
			weights[i] = 0
			continue
		}
		if temp <= 0 {
			// Deterministic argmax – handled later.
			weights[i] = float64(v)
			continue
		}
		// Stable softmax over log(v).
		weights[i] = math.Exp(math.Log(float64(v)) / temp)
	}

	// Normalise to a probability distribution.
	probs := make([]float64, len(weights))
	if temp <= 0 {
		// Find the max visit count; deterministic by lexical order.
		maxVisits := -1
		for _, v := range visits {
			if v > maxVisits {
				maxVisits = v
			}
		}
		// Assign probability 1 to the first key with max visits.
		for i, k := range keys {
			if visits[k] == maxVisits {
				probs[i] = 1.0
				break
			}
		}
	} else {
		sumWeights := 0.0
		for _, w := range weights {
			sumWeights += w
		}
		if sumWeights > 0 {
			for i, w := range weights {
				probs[i] = w / sumWeights
			}
		}
	}

	// Assemble targets.
	result := make(map[string]KILMT12Target, len(keys))
	for i, k := range keys {
		val, has := returns[k]
		if !has {
			val = 0
		}
		result[k] = KILMT12Target{Policy: probs[i], Value: val}
	}
	return result, nil
}
