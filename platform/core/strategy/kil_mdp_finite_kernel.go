package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

// Internal MDP type definitions
// Use internal names to avoid collision with other KILMD757Action/State types in the package.

type KILMDP01MDPState string

type KILMDP01MDPAction string

// Transition represents a probabilistic outcome from a state and action.
// It refers to MDPState to keep the semantics clear.

type KILMDP01Transition struct {
	KILMDP01State KILMDP01MDPState
	Prob          float64
	Reward        float64
}

// MDPReference is a normalized immutable representation of an MDP.
// It contains canonical orders of states, actions, horizon, gamma, and transitions.
// The Hash field is a SHA256 hex string of the canonical representation.
// It is computed only on validation success.
type KILMDP01MDPReference struct {
	States  []KILMDP01MDPState
	Actions []KILMDP01MDPAction
	Horizon int
	Gamma   float64
	Trans   map[KILMDP01MDPState]map[KILMDP01MDPAction][]KILMDP01Transition
	Hash    string
}

const KILMDP01probTolerance = 1e-6

// BuildMDPReference validates the inputs and returns a canonical MDPReference.
// It will return an error if any validation constraint is violated.
func KILMDP01BuildMDPReference(states []KILMDP01MDPState, actions []KILMDP01MDPAction, trans map[KILMDP01MDPState]map[KILMDP01MDPAction][]KILMDP01Transition, terminal map[KILMDP01MDPState]bool, horizon int, gamma float64) (*KILMDP01MDPReference, error) {
	// basic sanity
	if horizon < 0 {
		return nil, fmt.Errorf("horizon must be non‑negative: %d", horizon)
	}
	if gamma < 0 || gamma > 1 {
		return nil, fmt.Errorf("gamma must be in [0,1]: %v", gamma)
	}
	// collect allowed sets
	stateSet := make(map[KILMDP01MDPState]struct{}, len(states))
	for _, s := range states {
		stateSet[s] = struct{}{}
	}
	actionSet := make(map[KILMDP01MDPAction]struct{}, len(actions))
	for _, a := range actions {
		actionSet[a] = struct{}{}
	}
	// All terminal must be known states
	for ts := range terminal {
		if _, ok := stateSet[ts]; !ok {
			return nil, fmt.Errorf("terminal state %s not in states list", ts)
		}
	}
	// Validation of transitions
	for s, atMap := range trans {
		if _, ok := stateSet[s]; !ok {
			return nil, fmt.Errorf("transition state %s not in states list", s)
		}
		for a, outs := range atMap {
			if _, ok := actionSet[a]; !ok {
				return nil, fmt.Errorf("action %s for state %s not in actions list", a, s)
			}
			sum := 0.0
			outcomeSet := make(map[KILMDP01MDPState]struct{})
			for _, t := range outs {
				if _, ok := stateSet[t.KILMDP01State]; !ok {
					return nil, fmt.Errorf("outcome state %s not in states list", t.KILMDP01State)
				}
				sum += t.Prob
				// check duplicate outcomes
				if _, dup := outcomeSet[t.KILMDP01State]; dup {
					return nil, fmt.Errorf("duplicate outcome state %s for state %s action %s", t.KILMDP01State, s, a)
				}
				outcomeSet[t.KILMDP01State] = struct{}{}
				if t.Prob < 0 || t.Prob > 1 {
					return nil, fmt.Errorf("invalid probability %v in transition from %s action %s", t.Prob, s, a)
				}
			}
			if sum < 1-KILMDP01probTolerance || sum > 1+KILMDP01probTolerance {
				return nil, fmt.Errorf("probabilities for state %s action %s sum to %v not within tolerance", s, a, sum)
			}
		}
	}
	// Prepare canonical ordering
	sortedStates := make([]KILMDP01MDPState, len(states))
	copy(sortedStates, states)
	sort.Slice(sortedStates, func(i, j int) bool { return sortedStates[i] < sortedStates[j] })
	sortedActions := make([]KILMDP01MDPAction, len(actions))
	copy(sortedActions, actions)
	sort.Slice(sortedActions, func(i, j int) bool { return sortedActions[i] < sortedActions[j] })
	// Build canonical string
	var sb strings.Builder
	sb.WriteString("states:")
	for i, s := range sortedStates {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString(string(s))
	}
	sb.WriteString("|actions:")
	for i, a := range sortedActions {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString(string(a))
	}
	sb.WriteString(fmt.Sprintf("|horizon:%d|gamma:%f", horizon, gamma))
	// transitions
	sb.WriteString("|transitions:")
	// deterministic order: state then action then outcome state
	for _, s := range sortedStates {
		atMap, ok := trans[s]
		if !ok {
			continue
		}
		for _, a := range sortedActions {
			outs, ok := atMap[a]
			if !ok {
				continue
			}
			// sort outcomes by state
			sort.Slice(outs, func(i, j int) bool { return outs[i].KILMDP01State < outs[j].KILMDP01State })
			for _, t := range outs {
				sb.WriteString(fmt.Sprintf("%s:%s->%s:%.6f:%.6f;", string(s), string(a), string(t.KILMDP01State), t.Prob, t.Reward))
			}
		}
	}
	canonical := sb.String()
	h := sha256.Sum256([]byte(canonical))
	ref := &KILMDP01MDPReference{
		States:  sortedStates,
		Actions: sortedActions,
		Horizon: horizon,
		Gamma:   gamma,
		Trans:   trans,
		Hash:    hex.EncodeToString(h[:]),
	}
	return ref, nil
}

// The following functions expose the hash computation directly for tests.
func KILMDP01ComputeMDPHash(canonical string) string {
	h := sha256.Sum256([]byte(canonical))
	return hex.EncodeToString(h[:])
}

// Alias exported types for compatibility with existing tests and user code.
// These aliases preserve the original names while delegating to internal names.
type KILMDP01State = KILMDP01MDPState

type KILMD757Action = KILMDP01MDPAction
