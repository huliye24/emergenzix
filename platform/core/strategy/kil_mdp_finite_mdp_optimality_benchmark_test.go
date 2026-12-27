package strategy

import "testing"

func KILMDP10floatEquals(a, b, tol float64) bool {
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff <= tol
}

func TestKILMDP10OptimalValue(t *testing.T) {
	mdp := KILMDP10ExampleMDP()
	V, policy := KILMDP10SolveComputedOptimal(mdp)
	if !KILMDP10floatEquals(V[mdp.Start], 3.5, 1e-6) {
		t.Fatalf("expected optimal value 3.5, got %v", V[mdp.Start])
	}
	if policy[mdp.Start] != KILMD765Action("a") {
		t.Fatalf("expected optimal action 'a' at start, got %v", policy[mdp.Start])
	}
}

func TestKILMDP10RandomPolicyValue(t *testing.T) {
	mdp := KILMDP10ExampleMDP()
	// Random policy: choose 'b' at start.
	policy := map[KILMDP10State]KILMD765Action{mdp.Start: KILMD765Action("b"), KILMDP10State(1): KILMD765Action("a"), KILMDP10State(2): KILMD765Action("a")}
	val := KILMDP10ExpectedValue(mdp, policy)
	if !KILMDP10floatEquals(val, 0.0, 1e-6) {
		t.Fatalf("expected value 0 for random policy, got %v", val)
	}
}

func TestKILMDP10StochasticExpectedValue(t *testing.T) {
	mdp := KILMDP10ExampleMDP()
	// Policy that aligns with optimal decisions.
	policy := map[KILMDP10State]KILMD765Action{mdp.Start: KILMD765Action("a"), KILMDP10State(1): KILMD765Action("a"), KILMDP10State(2): KILMD765Action("a")}
	val := KILMDP10ExpectedValue(mdp, policy)
	if !KILMDP10floatEquals(val, 3.5, 1e-6) {
		t.Fatalf("expected value 3.5 for optimal policy, got %v", val)
	}
}

func TestKILMDP10RewardMismatch(t *testing.T) {
	mdp := KILMDP10ExampleMDP()
	// Alter a reward to 10.0 for transition from state1->state3.
	mdp.Transitions[KILMDP10State(1)][KILMD765Action("a")][0].Reward = 10.0
	V, _ := KILMDP10SolveComputedOptimal(mdp)
	if !KILMDP10floatEquals(V[mdp.Start], 6.0, 1e-6) {
		t.Fatalf("expected optimal value 6.0 after reward change, got %v", V[mdp.Start])
	}
}
