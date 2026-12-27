package strategy

import (
	"fmt"
)

// KILMT09ExpandLegalPrior takes a prior distribution over the full action set
// and a boolean mask indicating which actions are legal for the current state.
// It returns a new probability distribution that contains only the legal
// actions and is normalized to sum to 1.  If the prior contains no support for
// any legal action, an error is returned.
func KILMT09ExpandLegalPrior(prior []float64, legalMask []bool) ([]float64, error) {
	if len(prior) == 0 || len(legalMask) == 0 {
		return nil, fmt.Errorf("prior or legal mask is empty")
	}
	if len(prior) != len(legalMask) {
		return nil, fmt.Errorf("prior and legal mask must be same length")
	}

	legalPrio := make([]float64, 0, len(prior))
	var sum float64
	for i, v := range prior {
		if legalMask[i] {
			legalPrio = append(legalPrio, v)
			sum += v
		}
	}

	if sum == 0 || len(legalPrio) == 0 {
		return nil, fmt.Errorf("no legal support in the prior")
	}

	for i := range legalPrio {
		legalPrio[i] /= sum
	}

	return legalPrio, nil
}
