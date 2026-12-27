package strategy

import (
	"math"
)

// State represents a state in a finite MDP.
// Id is a unique identifier for the state.
// Actions lists the legal actions available in this state.
// Terminal indicates whether this state is terminal.
// TransitionMap maps target state Id to transition probability.
// RewardMap maps target state Id to immediate reward received upon transitioning.
// The maps are per action, indexed by action name.
// For simplicity, this representation assumes a deterministic reward for each state transition.

type KILMDP06State struct {
	Id       int
	Terminal bool
	Actions  []*KILMD761Action
}

// KILMD761Action represents an action available from a state.
// TransitionMap defines probability mass from this state to target state Ids.
// RewardMap defines reward received for transitioning to target state Ids.
// Both maps must have identical keys.
// Rewards may differ per target state.
// Transition probabilities must sum to 1.0 for non-terminal states.
// For terminal states, an empty TransitionMap is acceptable.

type KILMD761Action struct {
	Name          string
	TransitionMap map[int]float64
	RewardMap     map[int]float64
}

// eps defines acceptable tolerance for floating point comparisons.
const KILMDP06eps = 1e-9

// mapsEqual checks that two maps have the same keys and values within tolerance.
func KILMDP06mapsEqual(a, b map[int]float64) bool {
	if len(a) != len(b) {
		return false
	}
	for k, va := range a {
		vb, ok := b[k]
		if !ok {
			return false
		}
		if math.Abs(va-vb) > KILMDP06eps {
			return false
		}
	}
	return true
}

// actionsEqual verifies that two actions are equivalent.
// This requires the same name, identical transition distributions and reward distributions.
func KILMDP06actionsEqual(a1, a2 *KILMD761Action) bool {
	if a1 == nil || a2 == nil {
		return a1 == a2
	}
	if a1.Name != a2.Name {
		return false
	}
	if !KILMDP06mapsEqual(a1.TransitionMap, a2.TransitionMap) {
		return false
	}
	if !KILMDP06mapsEqual(a1.RewardMap, a2.RewardMap) {
		return false
	}
	return true
}

// actionSet returns a map from action name to *KILMD761Action for quick lookup.
func KILMDP06actionSet(actions []*KILMD761Action) map[string]*KILMD761Action {
	m := make(map[string]*KILMD761Action, len(actions))
	for _, a := range actions {
		m[a.Name] = a
	}
	return m
}

// StatesEqual determines whether two states are bisimilar according to the
// criteria specified in the task description.
// It requires matching terminal status, identical set of legal action names, and
// for each action the transition probability masses to target blocks and reward
// distributions to match exactly (within tolerance).
func KILMDP06StatesEqual(s1, s2 *KILMDP06State) bool {
	if s1 == nil || s2 == nil {
		return s1 == s2
	}
	if s1.Terminal != s2.Terminal {
		return false
	}
	if len(s1.Actions) != len(s2.Actions) {
		return false
	}
	set1 := KILMDP06actionSet(s1.Actions)
	set2 := KILMDP06actionSet(s2.Actions)
	if len(set1) != len(set2) {
		return false
	}
	for name, a1 := range set1 {
		a2, ok := set2[name]
		if !ok {
			return false
		}
		if !KILMDP06actionsEqual(a1, a2) {
			return false
		}
	}
	return true
}

// Partition represents a partition block (equivalence class) of states.
// For this simplified implementation, it's a map from state Id to *State.
// It can be extended to include more metadata later if needed.
type KILMDP06Partition map[int]*KILMDP06State

// PartitionEqual checks if two partitions are identical in terms of contained
// state IDs and bisimilarity of corresponding states.
// The partitions must contain the same set of state IDs.
func KILMDP06PartitionEqual(p1, p2 KILMDP06Partition) bool {
	if len(p1) != len(p2) {
		return false
	}
	for id, s1 := range p1 {
		s2, ok := p2[id]
		if !ok {
			return false
		}
		if !KILMDP06StatesEqual(s1, s2) {
			return false
		}
	}
	return true
}

// end of file
