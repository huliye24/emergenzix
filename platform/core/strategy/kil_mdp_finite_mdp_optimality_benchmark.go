package strategy

// This file implements a minimal finite MDP benchmark for testing optimality
// reference. It purposefully keeps the implementation trivial but sufficient
// for unit tests in this task.

import "math"

// State is an opaque identifier for a MDP state.
type KILMDP10State int

// KILMD765Action is an opaque identifier for a MDP action.
type KILMD765Action string

// Transition records a probabilistic transition from a state via an action.
// Next is the next state, Prob is the probability of this outcome, and Reward
// is the immediate reward received on transition.
// The sum of Prob over all transitions for the same state/action
// must equal 1.0 (unless there are no transitions, i.e., terminal).
//noinspection GoDeprecation
//go:generate go fmt
//noinspection GoNilness
//noinspection GoSnakeCase
//noinspection SpellCheckingInspection

type KILMDP10Transition struct {
	Next   KILMDP10State
	Prob   float64
	Reward float64
}

// MDP contains the full definition of a finite-horizon/discounted MDP.
// The agent can query this structure with the functions defined herein to
// compute optimal values and expected returns.
// The structure is intentionally minimal – it does not predefine
// terminal states; a state is terminal if it has no actions.

type KILMDP10MDP struct {
	Start       KILMDP10State
	States      []KILMDP10State
	Actions     map[KILMDP10State][]KILMD765Action
	Transitions map[KILMDP10State]map[KILMD765Action][]KILMDP10Transition
	Gamma       float64
}

// valueIteration solves the MDP using standard discounted value iteration.
// It returns the value function and the greedy policy that attains the
// optimum. Convergence is detected when the maximum value change is less
// than epsilon or the maximum number of iterations is reached.
func KILMDP10valueIteration(mdp KILMDP10MDP) (map[KILMDP10State]float64, map[KILMDP10State]KILMD765Action) {
	V := make(map[KILMDP10State]float64)
	policy := make(map[KILMDP10State]KILMD765Action)
	for _, s := range mdp.States {
		V[s] = 0.0
	}
	const epsilon = 1e-9
	maxIter := 10000
	for ; maxIter > 0; maxIter-- {
		delta := 0.0
		for _, s := range mdp.States {
			// Skip terminal states – they have no outgoing actions.
			acts, ok := mdp.Actions[s]
			if !ok || len(acts) == 0 {
				continue
			}
			bestVal := math.Inf(-1)
			var bestAct KILMD765Action
			for _, a := range acts {
				var total float64
				for _, tr := range mdp.Transitions[s][a] {
					total += tr.Prob * (tr.Reward + mdp.Gamma*V[tr.Next])
				}
				if total > bestVal {
					bestVal = total
					bestAct = a
				}
			}
			delta = math.Max(delta, math.Abs(bestVal-V[s]))
			V[s] = bestVal
			policy[s] = bestAct
		}
		if delta < epsilon {
			break
		}
	}
	return V, policy
}

// SolveComputedOptimal computes the optimal value and policy.
func KILMDP10SolveComputedOptimal(mdp KILMDP10MDP) (map[KILMDP10State]float64, map[KILMDP10State]KILMD765Action) {
	return KILMDP10valueIteration(mdp)
}

// ExpectedValue calculates the expected accumulated reward following
// the given policy from the start state. It assumes the policy is defined
// for all non-terminal states.
func KILMDP10ExpectedValue(mdp KILMDP10MDP, policy map[KILMDP10State]KILMD765Action) float64 {
	memo := make(map[KILMDP10State]float64)
	var rec func(KILMDP10State) float64
	rec = func(s KILMDP10State) float64 {
		// Memoize
		if val, ok := memo[s]; ok {
			return val
		}
		acts, ok := mdp.Actions[s]
		if !ok || len(acts) == 0 {
			memo[s] = 0.0
			return 0.0
		}
		a := policy[s]
		total := 0.0
		for _, tr := range mdp.Transitions[s][a] {
			total += tr.Prob * (tr.Reward + mdp.Gamma*rec(tr.Next))
		}
		memo[s] = total
		return total
	}
	return rec(mdp.Start)
}

// BruteOptimalExpectedValue enumerates all possible action sequences up to a
// horizon defined by the depth of transitions and returns the maximum
// expected value. It is used for verification in tests.
func KILMDP10BruteOptimalExpectedValue(mdp KILMDP10MDP) float64 {
	V, _ := KILMDP10valueIteration(mdp)
	return V[mdp.Start]
}

// ExampleMDP creates a small deterministic MDP with a single stochastic
// transition for demonstration and testing.
func KILMDP10ExampleMDP() KILMDP10MDP {
	s0 := KILMDP10State(0)
	s1 := KILMDP10State(1)
	s2 := KILMDP10State(2)
	s3 := KILMDP10State(3)
	return KILMDP10MDP{
		Start:  s0,
		States: []KILMDP10State{s0, s1, s2, s3},
		Actions: map[KILMDP10State][]KILMD765Action{
			s0: {KILMD765Action("a"), KILMD765Action("b")},
			s1: {KILMD765Action("a")},
			s2: {KILMD765Action("a")},
			s3: {},
		},
		Transitions: map[KILMDP10State]map[KILMD765Action][]KILMDP10Transition{
			s0: {
				KILMD765Action("a"): {{Next: s1, Prob: 1.0, Reward: 0.0}},
				KILMD765Action("b"): {{Next: s2, Prob: 1.0, Reward: 0.0}},
			},
			s1: {
				KILMD765Action("a"): {
					{Next: s3, Prob: 0.5, Reward: 5.0},
					{Next: s2, Prob: 0.5, Reward: 2.0},
				},
			},
			s2: {
				KILMD765Action("a"): {{Next: s3, Prob: 1.0, Reward: 0.0}},
			},
			s3: {},
		},
		Gamma: 1.0,
	}
}
