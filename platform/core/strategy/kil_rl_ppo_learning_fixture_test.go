package strategy

import "testing"

func TestKILRL26OptimalPolicyAdvantageZero(t *testing.T) {
	adv, err := KILRL26Advantage(kilrl26BestPolicy)
	if err != nil {
		t.Fatalf("advantage calculation failed: %v", err)
	}
	if adv != 0 {
		t.Fatalf("expected advantage 0 for optimal policy, got %v", adv)
	}
}

func TestKILRL26SuboptimalPolicyAdvantageNegative(t *testing.T) {
	subOptimal := map[KILRL26State]KILRL26Action{
		State0: Action0,
		State1: Action0,
	}
	adv, err := KILRL26Advantage(subOptimal)
	if err != nil {
		t.Fatalf("advantage calculation failed: %v", err)
	}
	if adv >= 0 {
		t.Fatalf("expected negative advantage for suboptimal policy, got %v", adv)
	}
}

func TestKILRL26InvalidPolicy(t *testing.T) {
	invalid := map[KILRL26State]KILRL26Action{
		State0: 999, // illegal action
	}
	if _, err := KILRL26EpisodeReward(invalid, 0); err == nil {
		t.Fatalf("expected error for invalid policy, got nil")
	}
}

func TestKILRL26DeterministicReward(t *testing.T) {
	policy := map[KILRL26State]KILRL26Action{State0: Action1, State1: Action0}
	r1, err := KILRL26EpisodeReward(policy, 42)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	r2, err := KILRL26EpisodeReward(policy, 42)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if r1 != r2 {
		t.Fatalf("expected deterministic reward, got %v vs %v", r1, r2)
	}
}

func TestKILRL26DistinctTrials(t *testing.T) {
	p1 := map[KILRL26State]KILRL26Action{State0: Action1, State1: Action1}
	p2 := map[KILRL26State]KILRL26Action{State0: Action0, State1: Action1}
	r1, _ := KILRL26EpisodeReward(p1, 0)
	r2, _ := KILRL26EpisodeReward(p2, 0)
	if r1 == r2 {
		t.Fatalf("expected different rewards for distinct policies")
	}
}
