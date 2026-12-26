package strategy

import (
	"math"
	"testing"
)

func TestVMArithmetic(t *testing.T) {
	vm := NewKILFEDSLVMV0(10, 100, nil)
	instrs := []string{"push 2", "push 3", "add", "push 4", "sub"}
	if err := vm.Execute(instrs); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	stack := vm.Stack()
	if len(stack) != 1 || stack[0] != 1 {
		t.Fatalf("unexpected stack %v", stack)
	}
}

func TestVMNonCommutative(t *testing.T) {
	vm := NewKILFEDSLVMV0(10, 100, nil)
	instrs := []string{"push 5", "push 2", "sub"}
	if err := vm.Execute(instrs); err != nil {
		t.Fatalf("err: %v", err)
	}
	if v := vm.Stack()[0]; v != 3 {
		t.Fatalf("expected 3 got %v", v)
	}
}

func TestVMCallbackSum(t *testing.T) {
	cb := func(stack []float64) float64 {
		sum := 0.0
		for _, v := range stack {
			sum += v
		}
		return sum
	}
	vm := NewKILFEDSLVMV0(10, 100, map[string]func([]float64) float64{"sum": cb})
	instrs := []string{"push 1", "push 2", "cb:sum"}
	if err := vm.Execute(instrs); err != nil {
		t.Fatalf("err: %v", err)
	}
	stack := vm.Stack()
	if len(stack) != 3 || stack[2] != 3 {
		t.Fatalf("unexpected stack %v", stack)
	}
}

func TestVMMissingCallback(t *testing.T) {
	vm := NewKILFEDSLVMV0(10, 100, nil)
	err := vm.Execute([]string{"push 1", "cb:foo"})
	if err == nil || err != ErrMissingCallback {
		t.Fatalf("expected missing callback error, got %v", err)
	}
}

func TestVMDivZero(t *testing.T) {
	vm := NewKILFEDSLVMV0(10, 100, nil)
	err := vm.Execute([]string{"push 5", "push 0", "div"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !math.IsNaN(vm.Stack()[0]) {
		t.Fatalf("expected NaN for division by zero, got %v", vm.Stack()[0])
	}
}

func TestVMStepBudget(t *testing.T) {
	vm := NewKILFEDSLVMV0(10, 2, nil)
	err := vm.Execute([]string{"push 1", "push 2", "add", "push 3"})
	if err == nil || err != ErrStepBudgetExceeded {
		t.Fatalf("expected step budget exceeded error, got %v", err)
	}
}

func TestVMStackUnderflow(t *testing.T) {
	vm := NewKILFEDSLVMV0(10, 100, nil)
	err := vm.Execute([]string{"add"})
	if err == nil || err != ErrStackUnderflow {
		t.Fatalf("expected stack underflow, got %v", err)
	}
}

func TestVMPureInput(t *testing.T) {
	vm := NewKILFEDSLVMV0(10, 100, nil)
	instrs := []string{"push 7", "push 8", "push 9"}
	if err := vm.Execute(instrs); err != nil {
		t.Fatalf("err: %v", err)
	}
	stack := vm.Stack()
	if len(stack) != 3 || stack[0] != 7 || stack[1] != 8 || stack[2] != 9 {
		t.Fatalf("unexpected stack %v", stack)
	}
}
