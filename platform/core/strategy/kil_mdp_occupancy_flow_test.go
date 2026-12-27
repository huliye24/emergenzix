package strategy

import (
	"math"
	"testing"
)

// helper to compare floats within tolerance
func KILMDP05almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestKILMDP05BasicOccupancyFlow(t *testing.T) {
	states := []int{0, 1}
	actions := []int{0}
	trans := KILMDP05TransitionTable{
		0: map[int][]float64{0: []float64{0, 1}},
		1: map[int][]float64{0: []float64{0, 1}},
	}
	rewards := KILMDP05RewardTable{
		0: map[int]float64{0: 5.0},
		1: map[int]float64{0: 2.0},
	}
	mdp, err := KILMDP05NewMDP(states, actions, trans, rewards, 1.0)
	if err != nil {
		t.Fatalf("Failed to create MDP: %v", err)
	}
	init := []float64{1.0, 0.0}
	policy := KILMDP05Policy{0: 0, 1: 0}
	horizon := 3
	visits, rewardsVec, err := KILMDP05OccupancyFlow(mdp, init, policy, horizon)
	if err != nil {
		t.Fatalf("OccupancyFlow error: %v", err)
	}
	expectedVisits := [][]float64{{1, 0}, {0, 1}, {0, 1}, {0, 1}}
	for tIdx, vec := range expectedVisits {
		for sIdx, exp := range vec {
			if !KILMDP05almostEqual(visits[tIdx][sIdx], exp, 1e-12) {
				t.Fatalf("visits[%d][%d] = %f, expected %f", tIdx, sIdx, visits[tIdx][sIdx], exp)
			}
		}
	}
	expRewards := []float64{5.0, 2.0, 2.0, 2.0}
	for tIdx, r := range expRewards {
		if !KILMDP05almostEqual(rewardsVec[tIdx], r, 1e-12) {
			t.Fatalf("rewards[%d] = %f, expected %f", tIdx, rewardsVec[tIdx], r)
		}
	}
	disc := KILMDP05DiscountedReturn(rewardsVec, mdp.Gamma)
	if !KILMDP05almostEqual(disc, 11.0, 1e-12) {
		t.Fatalf("Discounted return %f, expected 11.0", disc)
	}
	if err := KILMDP05ValidateProbabilityConservation(visits); err != nil {
		t.Fatalf("probability conservation failed: %v", err)
	}
}

func TestKILMDP05UnreachableState(t *testing.T) {
	states := []int{0, 1, 2}
	actions := []int{0}
	trans := KILMDP05TransitionTable{
		0: map[int][]float64{0: []float64{0.5, 0.5, 0}},
		1: map[int][]float64{0: []float64{0, 1, 0}},
		2: map[int][]float64{0: []float64{0, 0, 1}},
	}
	rewards := KILMDP05RewardTable{
		0: map[int]float64{0: 1.0},
		1: map[int]float64{0: 2.0},
		2: map[int]float64{0: 3.0},
	}
	mdp, err := KILMDP05NewMDP(states, actions, trans, rewards, 1.0)
	if err != nil {
		t.Fatalf("NewMDP error: %v", err)
	}
	init := []float64{1, 0, 0}
	policy := KILMDP05Policy{0: 0, 1: 0, 2: 0}
	visits, rewardsVec, err := KILMDP05OccupancyFlow(mdp, init, policy, 2)
	if err != nil {
		t.Fatalf("OccupancyFlow error: %v", err)
	}
	if len(rewardsVec) == 0 {
		t.Fatalf("rewards vector is empty")
	}
	for tIdx := 0; tIdx <= 2; tIdx++ {
		if visits[tIdx][2] != 0 {
			t.Fatalf("state 2 visited at step %d, expected 0", tIdx)
		}
	}
	if err := KILMDP05ValidateProbabilityConservation(visits); err != nil {
		t.Fatalf("probability conservation failed: %v", err)
	}
}

func TestKILMDP05AllAbsorbing(t *testing.T) {
	states := []int{0, 1}
	actions := []int{0}
	trans := KILMDP05TransitionTable{
		0: map[int][]float64{0: []float64{1, 0}},
		1: map[int][]float64{0: []float64{0, 1}},
	}
	rewards := KILMDP05RewardTable{
		0: map[int]float64{0: 4.0},
		1: map[int]float64{0: 6.0},
	}
	mdp, err := KILMDP05NewMDP(states, actions, trans, rewards, 1.0)
	if err != nil {
		t.Fatalf("NewMDP error: %v", err)
	}
	init := []float64{0.3, 0.7}
	policy := KILMDP05Policy{0: 0, 1: 0}
	horizon := 5
	visits, rewardsVec, err := KILMDP05OccupancyFlow(mdp, init, policy, horizon)
	if err != nil {
		t.Fatalf("OccupancyFlow error: %v", err)
	}
	for tIdx := 1; tIdx <= horizon; tIdx++ {
		if !KILMDP05almostEqual(visits[tIdx][0], init[0], 1e-12) || !KILMDP05almostEqual(visits[tIdx][1], init[1], 1e-12) {
			t.Fatalf("visits changed at step %d", tIdx)
		}
	}
	expectedStepReward := init[0]*rewards[0][0] + init[1]*rewards[1][0]
	for tIdx := 0; tIdx <= horizon; tIdx++ {
		if !KILMDP05almostEqual(rewardsVec[tIdx], expectedStepReward, 1e-12) {
			t.Fatalf("rewards[%d] = %f, expected %f", tIdx, rewardsVec[tIdx], expectedStepReward)
		}
	}
}

func TestKILMDP05DiscountGammaZero(t *testing.T) {
	states := []int{0}
	actions := []int{0}
	trans := KILMDP05TransitionTable{0: map[int][]float64{0: []float64{1}}}
	rewards := KILMDP05RewardTable{0: map[int]float64{0: 7.0}}
	mdp, err := KILMDP05NewMDP(states, actions, trans, rewards, 0.0)
	if err != nil {
		t.Fatalf("NewMDP error: %v", err)
	}
	init := []float64{1.0}
	policy := KILMDP05Policy{0: 0}
	horizon := 3
	visits, rewardsVec, err := KILMDP05OccupancyFlow(mdp, init, policy, horizon)
	if err != nil {
		t.Fatalf("OccupancyFlow error: %v", err)
	}
	for tIdx := 0; tIdx <= horizon; tIdx++ {
		if !KILMDP05almostEqual(visits[tIdx][0], 1.0, 1e-12) {
			t.Fatalf("visits[%d][0] = %f, expected 1", tIdx, visits[tIdx][0])
		}
	}
	for tIdx := 0; tIdx <= horizon; tIdx++ {
		if !KILMDP05almostEqual(rewardsVec[tIdx], 7.0, 1e-12) {
			t.Fatalf("rewards[%d] = %f, expected 7", tIdx, rewardsVec[tIdx])
		}
	}
	disc := KILMDP05DiscountedReturn(rewardsVec, mdp.Gamma)
	if !KILMDP05almostEqual(disc, 7.0, 1e-12) {
		t.Fatalf("discounted return %f, expected 7", disc)
	}
}

func TestKILMDP05InvalidInitSum(t *testing.T) {
	states := []int{0, 1}
	actions := []int{0}
	trans := KILMDP05TransitionTable{0: map[int][]float64{0: []float64{1, 0}}, 1: map[int][]float64{0: []float64{0, 1}}}
	rewards := KILMDP05RewardTable{0: map[int]float64{0: 1}, 1: map[int]float64{0: 2}}
	mdp, err := KILMDP05NewMDP(states, actions, trans, rewards, 1.0)
	if err != nil {
		t.Fatalf("NewMDP error: %v", err)
	}
	init := []float64{0.6, 0.5}
	policy := KILMDP05Policy{0: 0, 1: 0}
	_, _, err = KILMDP05OccupancyFlow(mdp, init, policy, 1)
	if err == nil {
		t.Fatalf("expected error for init sum != 1")
	}
}

func TestKILMDP05InvalidGamma(t *testing.T) {
	_, err := KILMDP05NewMDP([]int{0}, []int{0}, KILMDP05TransitionTable{0: map[int][]float64{0: []float64{1}}}, KILMDP05RewardTable{0: map[int]float64{0: 1}}, -0.5)
	if err == nil {
		t.Fatalf("expected error for negative gamma")
	}
}

// End of tests
