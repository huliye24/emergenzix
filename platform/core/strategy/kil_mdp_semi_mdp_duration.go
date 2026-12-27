// Package strategy provides utility types for strategy calculations.
// This file implements a semi‑Markov Decision Process (semi‑MDP) duration reference.
package strategy

import (
	"errors"
	"math"
	"strconv"
)

// Step represents a transition step with a logical compute-step duration in positive bounded integer ticks.
// Reward is a pointer; nil indicates missing or incomplete reward information.
// Duration must be > 0.
type KILMDP08Step struct {
	Duration int
	Reward   *float64
}

// SemiMDP holds the discount factor gamma for a semi‑MDP.
// Gamma should be in [0,1] inclusive.
type KILMDP08SemiMDP struct {
	gamma float64
}

// NewSemiMDP creates a new SemiMDP instance with the given discount factor.
func KILMDP08NewSemiMDP(gamma float64) (*KILMDP08SemiMDP, error) {
	if gamma < 0.0 || gamma > 1.0 {
		return nil, errors.New("gamma must be between 0 and 1 inclusive")
	}
	return &KILMDP08SemiMDP{gamma: gamma}, nil
}

// Return computes the accumulated discounted reward over a slice of steps.
// The reward of each step is assumed to occur at the end of its duration.
// An error is returned if a step has non‑positive duration or if a step has a nil reward
// (representing an incomplete evaluation). The iteration order is deterministic.
func (m *KILMDP08SemiMDP) Return(steps []KILMDP08Step) (float64, error) {
	var total float64
	var elapsed int
	for i, s := range steps {
		if s.Duration <= 0 {
			return 0, errors.New("step duration must be positive")
		}
		if s.Reward == nil {
			return 0, errors.New("missing reward at step " + strconv.Itoa(i))
		}
		elapsed += s.Duration
		weight := math.Pow(m.gamma, float64(elapsed))
		total += weight * *s.Reward
	}
	return total, nil
}
