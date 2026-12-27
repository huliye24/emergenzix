package strategy

import (
	"math"
	"testing"
)

func TestKILVM04Execute_Add(t *testing.T) {
	init := KILVM04RegSet{Val: [2]float64{11, 10}, Defined: [2]bool{true, true}}
	prog := []KILVM04Instruction{{Op: OpAdd, Dst: 0, S0: 0, S1: 1}}
	r, err := KILVM04Execute(prog, init)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !r.Defined[0] || r.Val[0] != 21 {
		t.Fatalf("unexpected result: got %#v", r.Val)
	}
}

func TestKILVM04Execute_Sub(t *testing.T) {
	init := KILVM04RegSet{Val: [2]float64{12, 10}, Defined: [2]bool{true, true}}
	prog := []KILVM04Instruction{{Op: OpSub, Dst: 0, S0: 0, S1: 1}}
	r, err := KILVM04Execute(prog, init)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !r.Defined[0] || r.Val[0] != 2 {
		t.Fatalf("unexpected result: got %#v", r.Val)
	}
}

func TestKILVM04Execute_Mul(t *testing.T) {
	init := KILVM04RegSet{Val: [2]float64{3, 4}, Defined: [2]bool{true, true}}
	prog := []KILVM04Instruction{{Op: OpMul, Dst: 0, S0: 0, S1: 1}}
	r, err := KILVM04Execute(prog, init)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !r.Defined[0] || r.Val[0] != 12 {
		t.Fatalf("unexpected result: got %#v", r.Val)
	}
}

func TestKILVM04Execute_Div(t *testing.T) {
	init := KILVM04RegSet{Val: [2]float64{12, 4}, Defined: [2]bool{true, true}}
	prog := []KILVM04Instruction{{Op: OpDiv, Dst: 0, S0: 0, S1: 1}}
	r, err := KILVM04Execute(prog, init)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !r.Defined[0] || r.Val[0] != 3 {
		t.Fatalf("unexpected result: got %#v", r.Val)
	}
}

func TestKILVM04Execute_DivZero(t *testing.T) {
	init := KILVM04RegSet{Val: [2]float64{10, 0}, Defined: [2]bool{true, true}}
	prog := []KILVM04Instruction{{Op: OpDiv, Dst: 0, S0: 0, S1: 1}}
	r, err := KILVM04Execute(prog, init)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Defined[0] {
		t.Fatalf("expected undefined, got %v", r.Val[0])
	}
}

func TestKILVM04Execute_SignedZeroDiv(t *testing.T) {
	negZero := math.Copysign(0, -1)
	init := KILVM04RegSet{Val: [2]float64{10, negZero}, Defined: [2]bool{true, true}}
	prog := []KILVM04Instruction{{Op: OpDiv, Dst: 0, S0: 0, S1: 1}}
	r, err := KILVM04Execute(prog, init)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Defined[0] {
		t.Fatalf("expected undefined due to signed zero, got %v", r.Val[0])
	}
}

func TestKILVM04Execute_MissingInput(t *testing.T) {
	init := KILVM04RegSet{Defined: [2]bool{false, false}}
	prog := []KILVM04Instruction{{Op: OpAdd, Dst: 0, S0: 0, S1: 1}}
	r, err := KILVM04Execute(prog, init)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Defined[0] {
		t.Fatalf("expected undefined due to missing inputs, got %v", r.Val[0])
	}
}

func TestKILVM04Execute_Overflow(t *testing.T) {
	big := 1e308
	init := KILVM04RegSet{Val: [2]float64{big, big}, Defined: [2]bool{true, true}}
	prog := []KILVM04Instruction{{Op: OpMul, Dst: 0, S0: 0, S1: 1}}
	r, err := KILVM04Execute(prog, init)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Defined[0] {
		t.Fatalf("expected undefined due to overflow, got %v", r.Val[0])
	}
}

func TestKILVM04Execute_NaN(t *testing.T) {
	init := KILVM04RegSet{Val: [2]float64{math.NaN(), 5}, Defined: [2]bool{true, true}}
	prog := []KILVM04Instruction{{Op: OpAdd, Dst: 0, S0: 0, S1: 1}}
	r, err := KILVM04Execute(prog, init)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Defined[0] {
		t.Fatalf("expected undefined due to NaN input, got %v", r.Val[0])
	}
}

func TestKILVM04Execute_InvalidProgram(t *testing.T) {
	init := KILVM04RegSet{Val: [2]float64{1, 1}, Defined: [2]bool{true, true}}
	prog := []KILVM04Instruction{{Op: KILVM04OpCode(999), Dst: 0, S0: 0, S1: 1}}
	_, err := KILVM04Execute(prog, init)
	if err == nil {
		t.Fatalf("expected error for invalid opcode")
	}
}

func TestKILVM04Execute_Mask(t *testing.T) {
	init := KILVM04RegSet{Val: [2]float64{5, 3}, Defined: [2]bool{true, true}}
	prog := []KILVM04Instruction{{Op: OpMask, Dst: 0, S0: 0, S1: 1}}
	r, err := KILVM04Execute(prog, init)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !r.Defined[0] || r.Val[0] != 1 {
		t.Fatalf("expected 1 after mask, got %v", r.Val[0])
	}
}
