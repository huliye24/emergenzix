package historical

import (
	"errors"
	"fmt"
	"math"
)

// TransitionResponseCohort encapsulates a set of post‑transition price
// observations for a specific market asset. The cohort is considered
// valid when all supplied prices are finite numeric values.
//
// This is a minimal implementation used for the purpose of the
// historical transition response tests. It intentionally keeps the
// API small while still reflecting reasonable safety checks.

// TransitionResponseCohort is a container for price samples following a
// market‑state transition.
type ME29TransitionResponseCohort struct {
	Prices []float64
}

// NewTransitionResponseCohort validates the input slice and returns a
// new cohort.  It rejects empty slices or slices that contain NaN or
// infinite values.
func ME29NewTransitionResponseCohort(prices []float64) (*ME29TransitionResponseCohort, error) {
	if len(prices) == 0 {
		return nil, errors.New("price slice cannot be empty")
	}
	for i, p := range prices {
		if math.IsNaN(p) || math.IsInf(p, 0) {
			return nil, fmt.Errorf("invalid price at index %d", i)
		}
	}
	return &ME29TransitionResponseCohort{Prices: prices}, nil
}

// Mean computes the arithmetic mean of the cohort prices. The function
// panics if the cohort has zero length – callers are expected to call
// the constructor first.
func (c *ME29TransitionResponseCohort) Mean() float64 {
	if len(c.Prices) == 0 {
		return math.NaN()
	}
	sum := 0.0
	for _, v := range c.Prices {
		sum += v
	}
	return sum / float64(len(c.Prices))
}
