package strategy

import (
	"errors"
	"math"
	"testing"
)

// helper to compute loss −A*log π(a)
func KILRL05loss(logits []float64, mask []bool, action int, advantage float64) (float64, error) {
	n := len(logits)
	if n != len(mask) {
		return 0, errors.New("logits and mask length mismatch")
	}
	// compute softmax over legal actions
	var maxLogit float64 = math.Inf(-1)
	legalCount := 0
	for i, v := range logits {
		if !mask[i] {
			continue
		}
		legalCount++
		if v > maxLogit {
			maxLogit = v
		}
	}
	if legalCount == 0 {
		return 0, errors.New("no legal actions")
	}
	if action < 0 || action >= n {
		return 0, errors.New("action out of range")
	}
	if !mask[action] {
		return 0, errors.New("action illegal")
	}
	var sumExp float64
	probs := make([]float64, n)
	for i, v := range logits {
		if !mask[i] {
			continue
		}
		expVal := math.Exp(v - maxLogit)
		probs[i] = expVal
		sumExp += expVal
	}
	for i := range probs {
		if mask[i] {
			probs[i] /= sumExp
		}
	}
	return -advantage * math.Log(probs[action]), nil
}

func TestKILRL05KILRLPolicyGradient_TwoToken(t *testing.T) {
	logits := []float64{0, 0}
	mask := []bool{true, true}
	adv := 1.0
	action := 0
	grads, err := KILRL05KILRLPolicyGradient(logits, mask, adv, action)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []float64{-0.5, 0.5}
	for i, v := range grads {
		if math.Abs(v-expected[i]) > 1e-9 {
			t.Errorf("grad[%d] expected %v, got %v", i, expected[i], v)
		}
	}
}

func TestKILRL05KILRLPolicyGradient_NegativeAdvantage(t *testing.T) {
	logits := []float64{0, 0}
	mask := []bool{true, true}
	adv := -1.0
	action := 0
	grads, err := KILRL05KILRLPolicyGradient(logits, mask, adv, action)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []float64{0.5, -0.5}
	for i, v := range grads {
		if math.Abs(v-expected[i]) > 1e-9 {
			t.Errorf("grad[%d] expected %v, got %v", i, expected[i], v)
		}
	}
}

func TestKILRL05KILRLPolicyGradient_ZeroAdvantage(t *testing.T) {
	logits := []float64{1.2, -0.7, 0.3}
	mask := []bool{true, true, true}
	adv := 0.0
	action := 1
	grads, err := KILRL05KILRLPolicyGradient(logits, mask, adv, action)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, v := range grads {
		if math.Abs(v) > 1e-12 {
			t.Errorf("expected 0 gradient, got %v", v)
		}
	}
}

func TestKILRL05KILRLPolicyGradient_ExtremeLogits(t *testing.T) {
	logits := []float64{1000, 0}
	mask := []bool{true, true}
	adv := 1.0
	action := 0
	grads, err := KILRL05KILRLPolicyGradient(logits, mask, adv, action)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// prob[0] should be ~1 , so grad[0] ~ 0, grad[1] ~ 0
	if math.Abs(grads[0]) > 1e-3 {
		t.Errorf("grad[0] expected near 0, got %v", grads[0])
	}
	if math.Abs(grads[1]) > 1e-3 {
		t.Errorf("grad[1] expected near 0, got %v", grads[1])
	}
}

func TestKILRL05KILRLPolicyGradient_MaskGradientZero(t *testing.T) {
	logits := []float64{0.5, -0.5}
	mask := []bool{true, false}
	adv := 1.0
	action := 0
	grads, err := KILRL05KILRLPolicyGradient(logits, mask, adv, action)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Illegal token should have zero gradient
	if grads[1] != 0.0 {
		t.Errorf("illegal token grad expected 0, got %v", grads[1])
	}
	// Legal token grad should be advantage*(1-1)=0 because action is the only legal
	if grads[0] != 0.0 {
		t.Errorf("legal token grad expected 0, got %v", grads[0])
	}
}

func TestKILRL05KILRLPolicyGradient_SumConservation(t *testing.T) {
	// Ensure sum of gradients over legal actions is zero
	logits := []float64{0.1, -0.2, 0.3}
	mask := []bool{true, true, true}
	adv := 2.0
	action := 2
	grads, err := KILRL05KILRLPolicyGradient(logits, mask, adv, action)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var sum float64
	for i, v := range grads {
		if mask[i] {
			sum += v
		}
	}
	if math.Abs(sum) > 1e-12 {
		t.Errorf("sum of legal gradients expected 0, got %v", sum)
	}
}

func TestKILRL05KILRLPolicyGradient_FiniteDifference(t *testing.T) {
	logits := []float64{0.2, -0.5}
	mask := []bool{true, true}
	adv := 1.0
	action := 0
	// analytic gradients
	gAnalytic, err := KILRL05KILRLPolicyGradient(logits, mask, adv, action)
	if err != nil {
		t.Fatalf("analytic error: %v", err)
	}
	// compute loss for baseline
	baseLoss, _ := KILRL05loss(logits, mask, action, adv)

	h := 1e-6
	for idx := range logits {
		perturbed := make([]float64, len(logits))
		copy(perturbed, logits)
		perturbed[idx] += h
		pertLoss, _ := KILRL05loss(perturbed, mask, action, adv)
		finDiff := (pertLoss - baseLoss) / h
		if math.Abs(finDiff-gAnalytic[idx]) > 1e-4 {
			t.Errorf("finite diff mismatch idx %d: expected %v, got %v", idx, gAnalytic[idx], finDiff)
		}
	}
}
