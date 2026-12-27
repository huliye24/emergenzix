package strategy

import (
	"math"
	"testing"
)

func TestKILMDP04BellmanDeterministic(t *testing.T) {
	mdp := KILMDP04MDP{
		States:  []int{0, 1},
		Actions: []string{"a", "b"},
		Transitions: map[int]map[string][]KILMDP04Transition{
			0: {
				"a": {{Next: 1, Prob: 1.0}},
				"b": {{Next: 0, Prob: 1.0}},
			},
			1: {
				"a": {{Next: 1, Prob: 1.0}},
				"b": {{Next: 1, Prob: 1.0}},
			},
		},
		Rewards: map[int]map[string]float64{
			0: {"a": 0.0, "b": 0.0},
			1: {"a": 0.0, "b": 0.0},
		},
		Gamma:   1.0,
		Horizon: 2,
	}

	res, err := KILMDP04BellmanOptimal(mdp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Policy[0] != "a" {
		t.Fatalf("expected action 'a', got %s", res.Policy[0])
	}
	// values at t=0 for state 0 should be 0
	v0 := res.Values[0][0]
	if math.Abs(v0-0.0) > 1e-12 {
		t.Fatalf("expected value 0, got %v", v0)
	}
}

func TestKILMDP04BellmanStochasticTie(t *testing.T) {
	mdp := KILMDP04MDP{
		States:  []int{0, 1, 2},
		Actions: []string{"x", "y"},
		Transitions: map[int]map[string][]KILMDP04Transition{
			0: {
				"x": {{Next: 1, Prob: 0.5}, {Next: 2, Prob: 0.5}},
				"y": {{Next: 1, Prob: 0.5}, {Next: 2, Prob: 0.5}},
			},
			1: {"x": {{Next: 1, Prob: 1}}, "y": {{Next: 1, Prob: 1}}},
			2: {"x": {{Next: 2, Prob: 1}}, "y": {{Next: 2, Prob: 1}}},
		},
		Rewards: map[int]map[string]float64{
			0: {"x": 1.0, "y": 1.0},
			1: {"x": 2.0, "y": 2.0},
			2: {"x": 3.0, "y": 3.0},
		},
		Gamma:   0.9,
		Horizon: 1,
	}

	res, err := KILMDP04BellmanOptimal(mdp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// At horizon 1, action values should be equal; tie breaker should choose lexicographically smaller action "x".
	if res.Policy[0] != "x" {
		t.Fatalf("expected action 'x' due to tie-breaking, got %s", res.Policy[0])
	}
}

func TestKILMDP04InvalidHorizon(t *testing.T) {
	mdp := KILMDP04MDP{Horizon: 0, Gamma: 0.99}
	if _, err := KILMDP04BellmanOptimal(mdp); err == nil {
		t.Fatalf("expected error for zero horizon")
	}
}

func TestKILMDP04NonFiniteTransition(t *testing.T) {
	mdp := KILMDP04MDP{
		States:      []int{0},
		Actions:     []string{"a"},
		Transitions: map[int]map[string][]KILMDP04Transition{0: {"a": {{Next: 0, Prob: -0.1}}}},
		Rewards:     map[int]map[string]float64{0: {"a": 0.0}},
		Gamma:       0.9,
		Horizon:     2,
	}
	if _, err := KILMDP04BellmanOptimal(mdp); err == nil {
		t.Fatalf("expected error for negative probability")
	}
}
