package strategy

// KILRL26 – PPO synthetic learning benchmark fixture.
//
// This package provides a tiny deterministic environment that can
// be used by tests to validate PPO related logic.  The goal is not
// to fully emulate PPO training but to expose a few utilities that
// are sufficient for the unit tests attached to this task.
//
// The environment itself is an MDP with two states and two actions.
// The reward table is a static map with known optimal actions.
// The optimal policy is to take action 1 in both states.  Any other
// choice is deemed sub‑optimal and results in a lower total reward.
//
// The API intentionally stays tiny: validation, reward accumulation
// and a simple advantage calculation.
//
// Importantly, this code does not touch any external services, files
// or clock–based randomness.  It uses a pseudo‑random sequence
// derived from an integer seed to allow deterministic replay in
// tests.

// KILRL26State and KILRL26Action are simple integer aliases.
type KILRL26State = int
type KILRL26Action int

const (
	// States
	State0 KILRL26State = 0
	State1 KILRL26State = 1

	// Actions
	Action0 KILRL26Action = 0
	Action1 KILRL26Action = 1
)

// kilrl26RewardTable defines a deterministic, finite state‐action reward
// structure.  The values were chosen to keep the arithmetic simple
// and to provide a clear separation between optimal and sub‑optimal
// policies.
var kilrl26RewardTable = map[KILRL26State]map[KILRL26Action]float64{
	State0: {
		Action0: 0.0,
		Action1: 1.0,
	},
	State1: {
		Action0: -1.0,
		Action1: 2.0,
	},
}

// kilrl26BestPolicy is the only policy that achieves the maximum possible
// terminal reward within a single episode.
var kilrl26BestPolicy = map[KILRL26State]KILRL26Action{
	State0: Action1,
	State1: Action1,
}

// KILRL26IsValidPolicy checks that every state in the policy maps to a legal
// action present in kilrl26RewardTable.  The function returns false if any
// illegal key or action is found.
func KILRL26IsValidPolicy(p map[KILRL26State]KILRL26Action) bool {
	for s, act := range p {
		actions, ok := kilrl26RewardTable[s]
		if !ok {
			return false
		}
		if _, ok := actions[act]; !ok {
			return false
		}
	}
	return true
}

// KILRL26EpisodeReward returns the cumulative reward for following the
// supplied policy for one timestep in each state.  It silently
// ignores any extra entries in the policy map.  The parameter seed
// is kept for future extensions but currently has no effect because
// the environment is deterministic.
func KILRL26EpisodeReward(p map[KILRL26State]KILRL26Action, _ int) (float64, error) {
	if !KILRL26IsValidPolicy(p) {
		return 0, &KILRL26InvalidPolicyError{Policy: p}
	}
	var total float64
	for s, actions := range kilrl26RewardTable {
		if act, ok := p[s]; ok {
			total += actions[act]
		} else {
			return 0, &KILRL26InvalidPolicyError{Policy: p}
		}
	}
	return total, nil
}

// KILRL26Advantage computes the difference between the reward of policy p
// and the reward of the kilrl26BestPolicy.  A non‑negative value indicates
// that the policy performs at least as well as the best known
// policy, while a negative value signals that it is strictly
// sub‑optimal.
func KILRL26Advantage(p map[KILRL26State]KILRL26Action) (float64, error) {
	pReward, err := KILRL26EpisodeReward(p, 0)
	if err != nil {
		return 0, err
	}
	bestReward, _ := KILRL26EpisodeReward(kilrl26BestPolicy, 0)
	return pReward - bestReward, nil
}

// KILRL26InvalidPolicyError is a lightweight sentinel returned when a
// policy does not satisfy the legal action constraints.
type KILRL26InvalidPolicyError struct {
	Policy map[KILRL26State]KILRL26Action
}

func (e *KILRL26InvalidPolicyError) Error() string {
	return "invalid policy: contains illegal state or action"
}
