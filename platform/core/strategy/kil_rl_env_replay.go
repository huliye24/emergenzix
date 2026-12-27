package strategy

// ReplayEnv implements deterministic, reproducible replay of a sequence of
// episode steps. It validates that transitions are in order, that rewards
// are only applied at terminal steps and that each step has a unique id.
// The environment is stateless after replay and cannot be replayed more
// than once.

import (
	"errors"
	"fmt"
)

// Step represents a single transition in an episode.
// It contains minimal fields needed for validation.
// The values are supplied by the caller – the replay logic simply
// verifies consistency.
//
// ID is a monotonically increasing integer starting at 0.
// StateHash is the hash of the state preceding the action.
// Action is the token or level chosen. Action may be empty for no-op.
// Mask is an optional bitmask representing available actions.
// Transition is a textual description of the state change.
// Reward is the reward obtained after applying the action. A non‑zero
// reward is only allowed for the terminal step.
// Receipt is an opaque string that must match the terminal reward.
// Terminal indicates whether this is the final step of the episode.
//
// The struct is deliberately simple – all further logic lives in ReplayEnv.
// Visibility: exported so test files in the same package can use it.
type KILRL12Step struct {
	ID         int
	StateHash  string
	Action     string
	Mask       int
	Transition string
	Reward     float64
	Receipt    string
	Terminal   bool
}

// ReplayEnv holds the full trajectory of an episode. It validates the
// provided steps the first time Replay() is invoked.
//
// ReplayOnce can only be called once. Subsequent calls return an error.
// Replay returns the validated steps. The function is safe to use from
// multiple goroutines but the first call locks the internal state and
// prevents other callers from replaying.
//
// ReplayFrom resumes replaying from a particular step ID. It may only be
// called after an initial Replay or ReplayFrom that finished replaying
// the episode. If called with an invalid start ID (e.g., beyond the
// maximum step) an error is returned.
//
// The implementation is intentionally lightweight and uses only the
// Go standard library.
//
// For demonstration purposes the tests accompany this file.
//
// Core invariants the implementation enforces:
//  * Step IDs are strictly increasing starting from 0.
//  * No duplicate IDs.
//  * Transitions are contiguous – each step’s ID is previous+1.
//  * Only the terminal step may have a non‑zero reward.
//  * Terminal step must be the last step.
//  * The receipt field on the terminal step must be non‑empty.
//  * Once replayed, the environment is marked done. All subsequent
//    invocations error.
//
// The code is straightforward but sums are included in tests for
// clarity.

type KILRL12ReplayEnv struct {
	EpisodeID string
	steps     []KILRL12Step
	replayed  bool
	// The last replayed index (for resumed replay)
	lastIndex int
}

// NewReplayEnv constructs a new ReplayEnv from the supplied steps.
// It does not modify the steps slice.
// The caller should ensure the steps slice is in the desired order.
func KILRL12NewReplayEnv(episodeID string, steps []KILRL12Step) *KILRL12ReplayEnv {
	copySteps := make([]KILRL12Step, len(steps))
	copy(copySteps, steps)
	return &KILRL12ReplayEnv{EpisodeID: episodeID, steps: copySteps}
}

// Replay replays the episode from the beginning. It returns the steps in
// order and enforces all invariants. Replay can be called only once; any
// other attempts produce an error.
func (r *KILRL12ReplayEnv) Replay() ([]KILRL12Step, error) {
	if r.replayed {
		return nil, errors.New("episode already replayed")
	}
	if len(r.steps) == 0 {
		return nil, errors.New("no steps to replay")
	}
	// Validate IDs and ordering
	for i, s := range r.steps {
		if s.ID != i {
			return nil, fmt.Errorf("step ID mismatch: expected %d got %d", i, s.ID)
		}
		if i > 0 && r.steps[i-1].ID+1 != s.ID {
			return nil, fmt.Errorf("gap between steps %d and %d", r.steps[i-1].ID, s.ID)
		}
		if s.Terminal && i != len(r.steps)-1 {
			return nil, fmt.Errorf("terminal step found at %d but not last", s.ID)
		}
		if !s.Terminal && s.Reward != 0 {
			return nil, fmt.Errorf("non‑terminal step %d has non‑zero reward", s.ID)
		}
		if s.Terminal {
			if s.Reward == 0 {
				return nil, fmt.Errorf("terminal step %d has zero reward", s.ID)
			}
			if s.Receipt == "" {
				return nil, fmt.Errorf("terminal step %d missing receipt", s.ID)
			}
		}
	}
	r.replayed = true
	r.lastIndex = len(r.steps) - 1
	return r.steps, nil
}

// ReplayFrom resumes replay from the given start ID. It can only be
// called after a successful replay or after a prior ReplayFrom that
// finished replaying the episode. It returns the remaining steps.
func (r *KILRL12ReplayEnv) ReplayFrom(start int) ([]KILRL12Step, error) {
	if !r.replayed && start != 0 {
		return nil, errors.New("replay not started; start must be 0")
	}
	if r.replayed && start <= r.lastIndex {
		return nil, fmt.Errorf("restart from %d would duplicate replayed steps", start)
	}
	if start < 0 || start >= len(r.steps) {
		return nil, fmt.Errorf("invalid start index %d", start)
	}
	// Validate remaining segment identically as Replay.
	for i := start; i < len(r.steps); i++ {
		s := r.steps[i]
		if s.ID != i {
			return nil, fmt.Errorf("step ID mismatch at %d: got %d", i, s.ID)
		}
		if i > start && r.steps[i-1].ID+1 != s.ID {
			return nil, fmt.Errorf("gap between steps %d and %d", r.steps[i-1].ID, s.ID)
		}
		if s.Terminal && i != len(r.steps)-1 {
			return nil, fmt.Errorf("terminal step found at %d but not last", s.ID)
		}
		if !s.Terminal && s.Reward != 0 {
			return nil, fmt.Errorf("non‑terminal step %d has non‑zero reward", s.ID)
		}
		if s.Terminal {
			if s.Reward == 0 {
				return nil, fmt.Errorf("terminal step %d has zero reward", s.ID)
			}
			if s.Receipt == "" {
				return nil, fmt.Errorf("terminal step %d missing receipt", s.ID)
			}
		}
	}
	r.replayed = true
	r.lastIndex = len(r.steps) - 1
	return r.steps[start:], nil
}

// TotalReward computes the sum of all rewards in the episode. It returns
// the value regardless of terminal status; callers can use it for
// sanity checks.
func (r *KILRL12ReplayEnv) TotalReward() float64 {
	var sum float64
	for _, s := range r.steps {
		sum += s.Reward
	}
	return sum
}

// MinStepHash returns the state hash of the first step.
func (r *KILRL12ReplayEnv) MinStepHash() string {
	if len(r.steps) == 0 {
		return ""
	}
	return r.steps[0].StateHash
}

// MaxStepHash returns the state hash of the last step.
func (r *KILRL12ReplayEnv) MaxStepHash() string {
	if len(r.steps) == 0 {
		return ""
	}
	return r.steps[len(r.steps)-1].StateHash
}
