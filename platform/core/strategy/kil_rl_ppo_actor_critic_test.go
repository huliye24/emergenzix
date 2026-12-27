package strategy

import (
	"math"
	"testing"
)

func TestKILRL23ForwardDeterministic(t *testing.T) {
	model := NewKILRL23LinearActorCritic(2, 2)
	features := []float64{1, 2}
	mask := []bool{true, true}
	logits, value, err := model.Forward(features, mask)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []float64{3, 3}
	if len(logits) != 2 || math.Abs(logits[0]-expected[0]) > 1e-12 || math.Abs(logits[1]-expected[1]) > 1e-12 {
		t.Fatalf("expected logits %v got %v", expected, logits)
	}
	if math.Abs(value-3) > 1e-12 {
		t.Fatalf("expected value 3 got %v", value)
	}
}

func TestKILRL23ForwardMask(t *testing.T) {
	model := NewKILRL23LinearActorCritic(2, 2)
	features := []float64{1, 2}
	mask := []bool{false, true}
	logits, _, err := model.Forward(features, mask)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !math.IsInf(logits[0], -1) {
		t.Fatalf("expected -inf for illegal action, got %v", logits[0])
	}
	if logits[1] != 3 {
		t.Fatalf("expected logit 3 for legal action, got %v", logits[1])
	}
}

func TestKILRL23ForwardErrorFeatureMismatch(t *testing.T) {
	model := NewKILRL23LinearActorCritic(2, 2)
	_, _, err := model.Forward([]float64{1}, []bool{true, true})
	if err == nil {
		t.Fatalf("expected error for feature mismatch")
	}
}

func TestKILRL23ForwardErrorMaskMismatch(t *testing.T) {
	model := NewKILRL23LinearActorCritic(2, 2)
	_, _, err := model.Forward([]float64{1, 2}, []bool{true})
	if err == nil {
		t.Fatalf("expected error for mask mismatch")
	}
}

func TestKILRL23GradientsExact(t *testing.T) {
	model := NewKILRL23LinearActorCritic(2, 2)
	features := []float64{1, 2}
	dLogits := []float64{0.5, -0.5}
	dValue := 1.0
	gradP, gradV, err := model.Gradients(features, dLogits, dValue)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Expected: gradient of linear is input * dLogits per action
	expectedP := []float64{0.5, 1.0, -0.5, -1.0}
	for i, g := range gradP {
		if math.Abs(g-expectedP[i]) > 1e-12 {
			t.Fatalf("gradP[%d] expected %v got %v", i, expectedP[i], g)
		}
	}
	expectedV := []float64{1, 2}
	for i, g := range gradV {
		if math.Abs(g-expectedV[i]) > 1e-12 {
			t.Fatalf("gradV[%d] expected %v got %v", i, expectedV[i], g)
		}
	}
}

func TestKILRL23GradientsNonfinite(t *testing.T) {
	model := NewKILRL23LinearActorCritic(2, 2)
	model.PolicyWeights[0] = math.NaN()
	_, _, err := model.Gradients([]float64{1, 2}, []float64{0.5, -0.5}, 1)
	if err == nil {
		t.Fatalf("expected error due to NaN weight")
	}
}

func TestKILRL23FiniteDifferences(t *testing.T) {
	eps := 1e-6
	model := NewKILRL23LinearActorCritic(2, 2)
	features := []float64{1.0, -2.0}
	dLogits := []float64{0.3, -0.1}
	dValue := 2.0
	// analytic gradient
	gradP, _, _ := model.Gradients(features, dLogits, dValue)

	for idx := range gradP {
		// perturb weight
		orig := model.PolicyWeights[idx]
		model.PolicyWeights[idx] = orig + eps
		logits1, val1, _ := model.Forward(features, []bool{true, true})
		loss1 := 0.0
		for a, l := range logits1 {
			loss1 += l * dLogits[a]
		}
		loss1 += val1 * dValue

		model.PolicyWeights[idx] = orig - eps
		logits2, val2, _ := model.Forward(features, []bool{true, true})
		loss2 := 0.0
		for a, l := range logits2 {
			loss2 += l * dLogits[a]
		}
		loss2 += val2 * dValue

		numGrad := (loss1 - loss2) / (2 * eps)
		if math.Abs(numGrad-gradP[idx]) > 1e-6 {
			t.Fatalf("finite diff mismatch at idx %d: analytic %v numeric %v", idx, gradP[idx], numGrad)
		}
		model.PolicyWeights[idx] = orig
	}
}

func TestKILRL23ImmutableInputs(t *testing.T) {
	model := NewKILRL23LinearActorCritic(3, 3)
	original := []float64{1, 2, 3}
	copyOriginal := make([]float64, len(original))
	copy(copyOriginal, original)
	_, _, err := model.Forward(original, []bool{true, true, true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i := range original {
		if original[i] != copyOriginal[i] {
			t.Fatalf("feature slice was modified at index %d", i)
		}
	}
}
