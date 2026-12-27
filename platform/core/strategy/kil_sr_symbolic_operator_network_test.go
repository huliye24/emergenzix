package strategy

import (
	"math"
	"testing"
)

func TestKILSR08ForwardAndGrad(t *testing.T) {
	nodes := []KILSR08Node{{KILSR08Op: KILSR08Add, InIdx: []int{2, 3}}, {KILSR08Op: KILSR08Mul, InIdx: []int{0, 4}}}
	net, err := NewKILSR08Network(nodes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	inp := []float64{1, 2, 1, 2, 3}
	out, err := net.Forward(inp)
	if err != nil {
		t.Fatalf("forward error: %v", err)
	}
	expected := 9.0
	if out != expected {
		t.Errorf("expected %v got %v", expected, out)
	}
	grad, err := net.Grad(inp)
	if err != nil {
		t.Fatalf("grad error: %v", err)
	}
	expectedGrad := []float64{0, 0, 3, 3, 3}
	for i, v := range expectedGrad {
		if grad[i] != v {
			t.Errorf("grad[%d] expected %v got %v", i, v, grad[i])
		}
	}
}

func TestKILSR08ConstructorErrors(t *testing.T) {
	// cycle: node 0 refers to node 1
	bad := []KILSR08Node{{KILSR08Op: KILSR08Add, InIdx: []int{1, 0}}, {KILSR08Op: KILSR08Mul, InIdx: []int{0, 2}}}
	if _, err := NewKILSR08Network(bad); err == nil {
		t.Errorf("expected error for cycle")
	}
	// wrong arity
	bad2 := []KILSR08Node{{KILSR08Op: KILSR08Add, InIdx: []int{0}}, {KILSR08Op: KILSR08Mul, InIdx: []int{0, 1}}}
	if _, err := NewKILSR08Network(bad2); err == nil {
		t.Errorf("expected error for arity")
	}
}

func TestKILSR08ForwardNonfinite(t *testing.T) {
	nodes := []KILSR08Node{{KILSR08Op: KILSR08Mul, InIdx: []int{1, 2}}}
	net, err := NewKILSR08Network(nodes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	inp := []float64{0, math.MaxFloat64, 2}
	if _, err := net.Forward(inp); err == nil {
		t.Errorf("expected non-finite result error")
	}
}
