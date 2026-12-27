package strategy

import "testing"

func TestKILMDP01MDPReferenceDeterministic(t *testing.T) {
	states := []KILMDP01State{"A", "B"}
	actions := []KILMD757Action{"move"}
	trans := map[KILMDP01State]map[KILMD757Action][]KILMDP01Transition{
		"A": {
			"move": {
				{KILMDP01State: "B", Prob: 1.0, Reward: 1.0},
			},
		},
	}
	terminal := map[KILMDP01State]bool{"B": true}
	horizon := 2
	gamma := 0.9
	ref, err := KILMDP01BuildMDPReference(states, actions, trans, terminal, horizon, gamma)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// compute expected hash manually
	canonical := "states:A,B|actions:move|horizon:2|gamma:0.900000|transitions:A:move->B:1.000000:1.000000;"
	expected := KILMDP01ComputeMDPHash(canonical)
	if ref.Hash != expected {
		t.Fatalf("hash mismatch: got %s want %s", ref.Hash, expected)
	}
}

func TestKILMDP01MDPReferenceStochastic(t *testing.T) {
	states := []KILMDP01State{"S1", "S2", "S3"}
	actions := []KILMD757Action{"a1"}
	trans := map[KILMDP01State]map[KILMD757Action][]KILMDP01Transition{
		"S1": {
			"a1": {
				{KILMDP01State: "S2", Prob: 0.6, Reward: 2.0},
				{KILMDP01State: "S3", Prob: 0.4, Reward: 1.0},
			},
		},
	}
	terminal := map[KILMDP01State]bool{"S2": true, "S3": true}
	horizon := 3
	gamma := 0.8
	_, err := KILMDP01BuildMDPReference(states, actions, trans, terminal, horizon, gamma)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestKILMDP01MDPReferenceInvalidProb(t *testing.T) {
	states := []KILMDP01State{"S1"}
	actions := []KILMD757Action{"a1"}
	trans := map[KILMDP01State]map[KILMD757Action][]KILMDP01Transition{
		"S1": {"a1": {{KILMDP01State: "S1", Prob: 0.5, Reward: 0}}},
	}
	terminal := map[KILMDP01State]bool{"S1": true}
	_, err := KILMDP01BuildMDPReference(states, actions, trans, terminal, 1, 0.5)
	if err == nil {
		t.Fatal("expected error for invalid probability sum")
	}
}

func TestKILMDP01MDPReferenceIllegalAction(t *testing.T) {
	states := []KILMDP01State{"S1"}
	actions := []KILMD757Action{"a1"}
	trans := map[KILMDP01State]map[KILMD757Action][]KILMDP01Transition{
		"S1": {"a2": {{KILMDP01State: "S1", Prob: 1.0, Reward: 0}}},
	}
	terminal := map[KILMDP01State]bool{"S1": true}
	_, err := KILMDP01BuildMDPReference(states, actions, trans, terminal, 1, 0.5)
	if err == nil {
		t.Fatal("expected error for illegal action")
	}
}

func TestKILMDP01MDPReferenceZeroHorizon(t *testing.T) {
	states := []KILMDP01State{"S1"}
	actions := []KILMD757Action{"a1"}
	trans := map[KILMDP01State]map[KILMD757Action][]KILMDP01Transition{"S1": {"a1": {{KILMDP01State: "S1", Prob: 1.0, Reward: 0}}}}
	terminal := map[KILMDP01State]bool{"S1": true}
	_, err := KILMDP01BuildMDPReference(states, actions, trans, terminal, 0, 0.5)
	if err != nil {
		t.Fatalf("expected success for zero horizon: %v", err)
	}
}

func TestKILMDP01MDPReferenceTerminalAbsorption(t *testing.T) {
	states := []KILMDP01State{"S1", "S2"}
	actions := []KILMD757Action{"a1"}
	trans := map[KILMDP01State]map[KILMD757Action][]KILMDP01Transition{"S1": {"a1": {{KILMDP01State: "S2", Prob: 1.0, Reward: 0}}}, "S2": {}}
	terminal := map[KILMDP01State]bool{"S2": true}
	_, err := KILMDP01BuildMDPReference(states, actions, trans, terminal, 2, 0.7)
	if err != nil {
		t.Fatalf("expected success with terminal absorption: %v", err)
	}
}
