package strategy

import (
	"errors"
	"math"
)

// Transition represents a stochastic transition from the current state to a next state with given probability.
// The probability should be in [0,1]. It is the responsibility of the caller to ensure that the probabilities
// for each action from a given state sum to 1.
type KILMDP04Transition struct {
	Next int
	Prob float64
}

// MDP represents a finite-horizon, discrete-time Markov Decision Process.
// States are identified by unique integer IDs.
// Actions are identified by unique string names.
// Transitions maps state -> action -> slice of Transition.
// Rewards maps state -> action -> immediate reward received when taking that action in that state.
// Gamma is the discount factor and Horizon is the number of steps to look ahead.
// Horizon must be a positive integer. Gamma must be in [0,1].
// The trader should not modify this struct after creation.
//
// Note: This struct is deliberately simple and does not depend on any other repository code.
// It is sufficient for testing small synthetic MDPs.

type KILMDP04MDP struct {
	States      []int
	Actions     []string
	Transitions map[int]map[string][]KILMDP04Transition
	Rewards     map[int]map[string]float64
	Gamma       float64
	Horizon     int
}

// BellmanResult contains the optimal policy and the value function
// for each state at the initial timestep. Values is a slice of length
// Horizon+1; Values[t] contains the value for each state when the remaining
// horizon is t. Positions in Values are indexed by the position of the
// state in MDP.States.
//
// Policy maps state ID to the chosen action at timestep 0.
//
// If the MDP is invalid, Result will be nil and Err non-nil.

type KILMDP04BellmanResult struct {
	Policy map[int]string
	Values [][]float64
}

// BellmanOptimal computes the optimal finite‑horizon policy for the
// provided MDP. It performs dynamic programming backward from the
// terminal time step. Ties are resolved lexicographically by action
// name.
//
// Returns an error if Horizon <= 0, Gamma not in [0,1], or if any
// transition probability is negative or NaN.
func KILMDP04BellmanOptimal(mdp KILMDP04MDP) (*KILMDP04BellmanResult, error) {
	if mdp.Horizon <= 0 {
		return nil, errors.New("horizon must be positive")
	}
	if mdp.Gamma < 0.0 || mdp.Gamma > 1.0 {
		return nil, errors.New("gamma must be between 0 and 1")
	}

	stateIndex := make(map[int]int, len(mdp.States))
	for i, s := range mdp.States {
		stateIndex[s] = i
	}
	// Initialize values for terminal step to zero for all states.
	values := make([][]float64, mdp.Horizon+1)
	for t := 0; t <= mdp.Horizon; t++ {
		values[t] = make([]float64, len(mdp.States))
	}

	const eps = 1e-12
	// Backward induction
	for t := mdp.Horizon - 1; t >= 0; t-- {
		for _, s := range mdp.States {
			bestVal := math.Inf(-1)
			bestAct := ""
			for _, a := range mdp.Actions {
				trans, ok := mdp.Transitions[s][a]
				if !ok {
					continue
				}
				var exp float64
				rew := 0.0
				if rMap, ok := mdp.Rewards[s]; ok {
					if r, ok := rMap[a]; ok {
						rew = r
					}
				}
				for _, tr := range trans {
					if tr.Prob < 0.0 || math.IsNaN(tr.Prob) {
						return nil, errors.New("invalid transition probability")
					}
					idx, ok := stateIndex[tr.Next]
					if !ok {
						return nil, errors.New("transition to unknown state")
					}
					exp += tr.Prob * values[t+1][idx]
				}
				exp = rew + mdp.Gamma*exp
				if math.IsNaN(exp) || math.IsInf(exp, 0) {
					return nil, errors.New("computed value is NaN or Inf")
				}
				if exp > bestVal+eps {
					bestVal = exp
					bestAct = a
				} else if math.Abs(exp-bestVal) <= eps && a < bestAct {
					bestVal = exp
					bestAct = a
				}
			}
			values[t][stateIndex[s]] = bestVal
		}
	}

	// Policy at initial timestep
	policy := make(map[int]string, len(mdp.States))
	t0 := 0
	for _, s := range mdp.States {
		bestVal := math.Inf(-1)
		bestAct := ""
		for _, a := range mdp.Actions {
			trans, ok := mdp.Transitions[s][a]
			if !ok {
				continue
			}
			var exp float64
			rew := 0.0
			if rMap, ok := mdp.Rewards[s]; ok {
				if r, ok := rMap[a]; ok {
					rew = r
				}
			}
			for _, tr := range trans {
				idx := stateIndex[tr.Next]
				exp += tr.Prob * values[t0+1][idx]
			}
			exp = rew + mdp.Gamma*exp
			if exp > bestVal+eps {
				bestVal = exp
				bestAct = a
			} else if math.Abs(exp-bestVal) <= eps && a < bestAct {
				bestVal = exp
				bestAct = a
			}
		}
		policy[s] = bestAct
	}

	return &KILMDP04BellmanResult{Policy: policy, Values: values}, nil
}

// debug string representation
func (br *KILMDP04BellmanResult) String() string {
	return "BellmanResult placeholder"
}
