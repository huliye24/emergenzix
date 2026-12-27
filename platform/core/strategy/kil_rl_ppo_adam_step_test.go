package strategy

import (
	"math"
	"testing"
)

func kilrl21ApproxEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestKILRL21AdamStepFirstStep(t *testing.T) {
	params := []float64{0, 0}
	grads := []float64{1, 1}
	state := &KILRL21AdamState{M: make([]float64, 2), V: make([]float64, 2), T: 0, Beta1: 0.9, Beta2: 0.999, LR: 0.01, Epsilon: 1e-8}

	newParams, newState, ok := KILRL21AdamStep(params, grads, state)
	if !ok {
		t.Fatalf("step failed on valid input")
	}

	expectedStep := 0.03162277660168379
	expectedParams := []float64{-expectedStep, -expectedStep}
	if !kilrl21ApproxEqual(newParams[0], expectedParams[0], 1e-9) || !kilrl21ApproxEqual(newParams[1], expectedParams[1], 1e-9) {
		t.Fatalf("unexpected params: %+v, expected %+v", newParams, expectedParams)
	}
	if newState.T != 1 {
		t.Fatalf("expected step counter 1 got %d", newState.T)
	}
	if !kilrl21ApproxEqual(newState.M[0], 0.1, 1e-9) || !kilrl21ApproxEqual(newState.V[0], 0.001, 1e-9) {
		t.Fatalf("unexpected state after first step: m=%v v=%v", newState.M, newState.V)
	}
}

func TestKILRL21AdamStepTwoSteps(t *testing.T) {
	params := []float64{0, 0}
	grads1 := []float64{1, 1}
	grads2 := []float64{0.5, 0.5}
	state := &KILRL21AdamState{M: make([]float64, 2), V: make([]float64, 2), T: 0, Beta1: 0.9, Beta2: 0.999, LR: 0.01, Epsilon: 1e-8}

	p1, s1, ok1 := KILRL21AdamStep(params, grads1, state)
	if !ok1 {
		t.Fatalf("first step failed")
	}
	p2, s2, ok2 := KILRL21AdamStep(p1, grads2, s1)
	if !ok2 {
		t.Fatalf("second step failed")
	}
	if s2.T != 2 {
		t.Fatalf("expected step counter 2 got %d", s2.T)
	}
	if kilrl21ApproxEqual(p2[0], p2[1], 0) != true {
		t.Fatalf("params not symmetric as expected")
	}
}

func TestKILRL21AdamStepZeroGrad(t *testing.T) {
	params := []float64{0.5, -0.5}
	grads := []float64{0, 0}
	state := &KILRL21AdamState{M: make([]float64, 2), V: make([]float64, 2), T: 0, Beta1: 0.9, Beta2: 0.999, LR: 0.01, Epsilon: 1e-8}
	newParams, newState, ok := KILRL21AdamStep(params, grads, state)
	if !ok {
		t.Fatalf("step failed on zero grad")
	}
	if newParams[0] != params[0] || newParams[1] != params[1] {
		t.Fatalf("parameters should not change on zero gradient")
	}
	if newState.T != 1 {
		t.Fatalf("step counter should increment")
	}
}

func TestKILRL21AdamStepNegGrad(t *testing.T) {
	params := []float64{1, -1}
	grads := []float64{-1, 1}
	state := &KILRL21AdamState{M: make([]float64, 2), V: make([]float64, 2), T: 0, Beta1: 0.9, Beta2: 0.999, LR: 0.01, Epsilon: 1e-8}
	newParams, _, ok := KILRL21AdamStep(params, grads, state)
	if !ok {
		t.Fatalf("step failed on negative grad")
	}
	if newParams[0] <= params[0] || newParams[1] >= params[1] {
		t.Fatalf("parameters did not move opposite to gradient")
	}
}

func TestKILRL21AdamStepNormClip(t *testing.T) {
	KILRL21GlobalNormClip = 1.0
	params := []float64{0, 0}
	grads := []float64{2, 0}
	state := &KILRL21AdamState{M: make([]float64, 2), V: make([]float64, 2), T: 0, Beta1: 0.9, Beta2: 0.999, LR: 0.01, Epsilon: 1e-8}
	newParams, _, ok := KILRL21AdamStep(params, grads, state)
	if !ok {
		t.Fatalf("step failed with clip")
	}
	expectedStep := 0.01 * 0.1 / (math.Sqrt(0.001) + 1e-8)
	expected := -expectedStep
	if !kilrl21ApproxEqual(newParams[0], expected, 1e-9) || !kilrl21ApproxEqual(newParams[1], 0, 1e-9) {
		t.Fatalf("unexpected params after clipping: %v", newParams)
	}
	KILRL21GlobalNormClip = 0
}

func TestKILRL21AdamStepNaNGrad(t *testing.T) {
	params := []float64{0, 0}
	grads := []float64{math.NaN(), 1}
	state := &KILRL21AdamState{M: make([]float64, 2), V: make([]float64, 2), T: 0, Beta1: 0.9, Beta2: 0.999, LR: 0.01, Epsilon: 1e-8}
	newParams, newState, ok := KILRL21AdamStep(params, grads, state)
	if ok {
		t.Fatalf("expected failure on NaN gradient")
	}
	if len(newParams) != len(params) {
		t.Fatalf("parameter length changed")
	}
	for i := range params {
		if newParams[i] != params[i] {
			t.Fatalf("parameter %d changed", i)
		}
	}
	if newState != state {
		t.Fatalf("state changed on NaN")
	}
}

func TestKILRL21AdamStepMismatchedState(t *testing.T) {
	params := []float64{0, 0}
	grads := []float64{1, 1}
	state := &KILRL21AdamState{M: make([]float64, 1), V: make([]float64, 1), T: 0, Beta1: 0.9, Beta2: 0.999, LR: 0.01, Epsilon: 1e-8}
	_, _, ok := KILRL21AdamStep(params, grads, state)
	if ok {
		t.Fatalf("expected failure on mismatched state length")
	}
}

func TestKILRL21AdamStepTOverflow(t *testing.T) {
	params := []float64{0, 0}
	grads := []float64{1, 1}
	state := &KILRL21AdamState{M: make([]float64, 2), V: make([]float64, 2), T: math.MaxInt, Beta1: 0.9, Beta2: 0.999, LR: 0.01, Epsilon: 1e-8}
	_, _, ok := KILRL21AdamStep(params, grads, state)
	if ok {
		t.Fatalf("expected failure on max int step counter")
	}
}
