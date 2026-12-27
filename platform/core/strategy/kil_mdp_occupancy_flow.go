package strategy

import (
	"fmt"
	"math"
	"math/rand"
)

// TransitionTable maps state→action→probabilities of next state.
// Each probabilities slice length must equal number of states.
type KILMDP05TransitionTable map[int]map[int][]float64

// RewardTable maps state→action→reward.
type KILMDP05RewardTable map[int]map[int]float64

// Policy maps state to chosen action.
type KILMDP05Policy map[int]int

// MDP encapsulates a deterministic policy simulation.
type KILMDP05MDP struct {
	States      []int
	Actions     []int
	Transitions KILMDP05TransitionTable
	Rewards     KILMDP05RewardTable
	Gamma       float64
	stateIndex  map[int]int // state to index
	actionSet   map[int]struct{}
}

// NewMDP validates and builds MDP.
func KILMDP05NewMDP(states, actions []int, trans KILMDP05TransitionTable, rewards KILMDP05RewardTable, gamma float64) (*KILMDP05MDP, error) {
	if gamma < 0.0 || gamma > 1.0 {
		return nil, fmt.Errorf("gamma %v out of [0,1]", gamma)
	}
	si := make(map[int]int, len(states))
	for i, s := range states {
		si[s] = i
	}
	as := make(map[int]struct{}, len(actions))
	for _, a := range actions {
		as[a] = struct{}{}
	}
	// Validate transitions: each state and action present.
	for _, s := range states {
		if _, ok := trans[s]; !ok {
			return nil, fmt.Errorf("missing transitions for state %v", s)
		}
		for a := range trans[s] {
			if _, ok := as[a]; !ok {
				return nil, fmt.Errorf("unknown action %v for state %v", a, s)
			}
			probs := trans[s][a]
			if len(probs) != len(states) {
				return nil, fmt.Errorf("probability slice length for state %v action %v is %d, expected %d", s, a, len(probs), len(states))
			}
			sum := 0.0
			for _, p := range probs {
				sum += p
			}
			if math.Abs(sum-1.0) > 1e-12 {
				return nil, fmt.Errorf("probabilities for state %v action %v do not sum to 1 (sum=%v)", s, a, sum)
			}
		}
	}
	// Ensure reward tables provide rewards for each state-action.
	for _, s := range states {
		if _, ok := rewards[s]; !ok {
			return nil, fmt.Errorf("missing rewards for state %v", s)
		}
		for a := range rewards[s] {
			if _, ok := as[a]; !ok {
				return nil, fmt.Errorf("unknown action %v for state %v rewards", a, s)
			}
		}
	}
	return &KILMDP05MDP{States: states, Actions: actions, Transitions: trans, Rewards: rewards, Gamma: gamma, stateIndex: si, actionSet: as}, nil
}

// OccupancyFlow simulates a frozen policy over horizon steps.
// Returns visits[0..horizon] where visits[0] is initial distribution.
func KILMDP05OccupancyFlow(mdp *KILMDP05MDP, init []float64, policy KILMDP05Policy, horizon int) ([][]float64, []float64, error) {
	if len(init) != len(mdp.States) {
		return nil, nil, fmt.Errorf("init length %d does not match states %d", len(init), len(mdp.States))
	}
	sum := 0.0
	for _, v := range init {
		sum += v
	}
	if math.Abs(sum-1.0) > 1e-12 {
		return nil, nil, fmt.Errorf("initial distribution does not sum to 1 (sum=%v)", sum)
	}
	visits := make([][]float64, horizon+1)
	visits[0] = make([]float64, len(mdp.States))
	copy(visits[0], init)
	rewardsVec := make([]float64, horizon+1)
	// compute reward for step 0
	rewardsVec[0] = KILMDP05computeReward(visits[0], mdp, policy)
	for t := 1; t <= horizon; t++ {
		next := make([]float64, len(mdp.States))
		for sIdx, s := range mdp.States {
			mass := visits[t-1][sIdx]
			if mass == 0 {
				continue
			}
			a, ok := policy[s]
			if !ok {
				return nil, nil, fmt.Errorf("policy missing action for state %v", s)
			}
			probs := mdp.Transitions[s][a]
			for nsIdx, prob := range probs {
				next[nsIdx] += mass * prob
			}
		}
		visits[t] = next
		rewardsVec[t] = KILMDP05computeReward(next, mdp, policy)
	}
	return visits, rewardsVec, nil
}

func KILMDP05computeReward(dist []float64, mdp *KILMDP05MDP, policy KILMDP05Policy) float64 {
	sum := 0.0
	for i, s := range mdp.States {
		a := policy[s]
		r := mdp.Rewards[s][a]
		sum += dist[i] * r
	}
	return sum
}

// DiscountedReturn sums discounted rewards.
func KILMDP05DiscountedReturn(rewards []float64, gamma float64) float64 {
	total := 0.0
	pow := 1.0
	for _, r := range rewards {
		total += r * pow
		pow *= gamma
	}
	return total
}

// ValidateProbabilityConservation checks that each visit slice sums to 1.
func KILMDP05ValidateProbabilityConservation(visits [][]float64) error {
	for t, vec := range visits {
		sum := 0.0
		for _, v := range vec {
			sum += v
		}
		if math.Abs(sum-1.0) > 1e-12 {
			return fmt.Errorf("step %d probability mass %v != 1", t, sum)
		}
	}
	return nil
}

// RandMDP builds a random MDP within bounds.
func KILMDP05RandMDP(numStates, numActions int, gamma float64) (*KILMDP05MDP, error) {
	states := make([]int, numStates)
	for i := 0; i < numStates; i++ {
		states[i] = i
	}
	actions := make([]int, numActions)
	for i := 0; i < numActions; i++ {
		actions[i] = i
	}
	trans := make(KILMDP05TransitionTable)
	rewards := make(KILMDP05RewardTable)
	for _, s := range states {
		trans[s] = make(map[int][]float64)
		rewards[s] = make(map[int]float64)
		for _, a := range actions {
			probs := make([]float64, numStates)
			sum := 0.0
			for i := 0; i < numStates; i++ {
				p := rand.Float64()
				probs[i] = p
				sum += p
			}
			for i := 0; i < numStates; i++ {
				probs[i] /= sum
			}
			trans[s][a] = probs
			rewards[s][a] = rand.Float64() * 10.0
		}
	}
	return KILMDP05NewMDP(states, actions, trans, rewards, gamma)
}

// RandPolicy generates a random deterministic policy.
func KILMDP05RandPolicy(states []int, actions []int) KILMDP05Policy {
	p := make(KILMDP05Policy)
	for _, s := range states {
		a := actions[rand.Intn(len(actions))]
		p[s] = a
	}
	return p
}

// SampleInitial draws initial state distribution from specified probs.
func KILMDP05SampleInitial(states []int, probs []float64) []float64 {
	if len(probs) != len(states) {
		return nil
	}
	return probs
}

// SamplePolicy random choice. Placeholder for compatibility.
func KILMDP05SamplePolicy(states []int, actions []int) KILMDP05Policy {
	return KILMDP05RandPolicy(states, actions)
}
