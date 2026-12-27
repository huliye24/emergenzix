package strategy

import (
	"math"
	"testing"
	"time"
)

func KILMDP08fptr(f float64) *float64 { return &f }

func TestKILMDP08SemiMDP_DelayedReward(t *testing.T) {
	mdp, err := KILMDP08NewSemiMDP(0.9)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	steps := []KILMDP08Step{{Duration: 5, Reward: KILMDP08fptr(0.0)}, {Duration: 10, Reward: KILMDP08fptr(10.0)}}
	total, err := mdp.Return(steps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := math.Pow(0.9, 15) * 10.0
	if math.Abs(total-expected) > 1e-8 {
		t.Fatalf("expected %v got %v", expected, total)
	}
}

func TestKILMDP08SemiMDP_UnequalDurations(t *testing.T) {
	mdp, _ := KILMDP08NewSemiMDP(0.5)
	steps := []KILMDP08Step{{Duration: 1, Reward: KILMDP08fptr(4.0)}, {Duration: 3, Reward: KILMDP08fptr(2.0)}}
	total, _ := mdp.Return(steps)
	exp := 4.0*math.Pow(0.5, 1) + 2.0*math.Pow(0.5, 4)
	if math.Abs(total-exp) > 1e-8 {
		t.Fatalf("unequal durations fail: %v vs %v", total, exp)
	}
}

func TestKILMDP08SemiMDP_GammaBoundaries(t *testing.T) {
	mdp0, _ := KILMDP08NewSemiMDP(0.0)
	steps0 := []KILMDP08Step{{Duration: 1, Reward: KILMDP08fptr(5.0)}}
	tot0, _ := mdp0.Return(steps0)
	if tot0 != 0.0 {
		t.Fatalf("gamma 0 expected 0 got %v", tot0)
	}
	mdp1, _ := KILMDP08NewSemiMDP(1.0)
	steps1 := []KILMDP08Step{{Duration: 1, Reward: KILMDP08fptr(5.0)}, {Duration: 2, Reward: KILMDP08fptr(3.0)}}
	tot1, _ := mdp1.Return(steps1)
	if math.Abs(tot1-8.0) > 1e-8 {
		t.Fatalf("gamma 1 expected 8 got %v", tot1)
	}
}

func TestKILMDP08SemiMDP_InvalidDuration(t *testing.T) {
	mdp, _ := KILMDP08NewSemiMDP(0.9)
	steps := []KILMDP08Step{{Duration: 0, Reward: KILMDP08fptr(5.0)}}
	if _, err := mdp.Return(steps); err == nil {
		t.Fatalf("expected error for non‑positive duration")
	}
}

func TestKILMDP08SemiMDP_OverflowDuration(t *testing.T) {
	mdp, _ := KILMDP08NewSemiMDP(0.9)
	steps := []KILMDP08Step{{Duration: -1, Reward: KILMDP08fptr(5.0)}}
	if _, err := mdp.Return(steps); err == nil {
		t.Fatalf("expected error for negative duration")
	}
}

func TestKILMDP08SemiMDP_IncompleteEvaluation(t *testing.T) {
	mdp, _ := KILMDP08NewSemiMDP(0.9)
	steps := []KILMDP08Step{{Duration: 1, Reward: KILMDP08fptr(5.0)}, {Duration: 2, Reward: nil}}
	if _, err := mdp.Return(steps); err == nil {
		t.Fatalf("expected error for missing reward")
	}
}

func TestKILMDP08SemiMDP_DeterministicTrace(t *testing.T) {
	mdp, _ := KILMDP08NewSemiMDP(0.9)
	steps := []KILMDP08Step{{Duration: 1, Reward: KILMDP08fptr(1.0)}, {Duration: 2, Reward: KILMDP08fptr(2.0)}}
	r1, _ := mdp.Return(steps)
	r2, _ := mdp.Return(steps)
	if r1 != r2 {
		t.Fatalf("deterministic trace mismatch: %v vs %v", r1, r2)
	}
}

func TestKILMDP08SemiMDP_NoScheduling(t *testing.T) {
	mdp, _ := KILMDP08NewSemiMDP(0.6)
	start := time.Now()
	steps := []KILMDP08Step{{Duration: 1, Reward: KILMDP08fptr(3.0)}, {Duration: 2, Reward: KILMDP08fptr(4.0)}}
	_, _ = mdp.Return(steps)
	elapsed := time.Since(start)
	if elapsed > time.Millisecond*10 {
		t.Fatalf("function took too long: %v", elapsed)
	}
}
