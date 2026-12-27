package strategy

import (
	"errors"
	"math"
)

// KILVM04 prefix for all symbols.

// KILVM04OpCode represents a two‑register operation.
// Only a small set of operations is allowed in the
// reference executor. Additional operations must
// be expressed by composing these primitives.
// The numeric values are stable and intentionally
// start at zero for compatibility with existing
// enum conventions.
//
//	OpAdd   – a + b
//	OpSub   – a - b
//	OpMul   – a * b
//	OpDiv   – a / b. Division by zero or NaN propagates UNKNOWN.
//	OpMask  – bitwise AND of the 32‑bit IEEE‑754 representation of a and b.
//
// Legacy systems may rely on the ordering of these constants.
// Do not reorder or insert new items without maintaining test
// coverage for all downstream callers that interpret the int
// values.
//
// KILVM04OpAdd=0, KILVM04OpSub=1, KILVM04OpMul=2, KILVM04OpDiv=3, KILVM04OpMask=4.
//
// The operations are intentionally lightweight – the reference
// executor is a deterministic drop‑in for unit testing and
// proof‑of‑concept evaluation.
//
// Safer to avoid using unsafe or reflective tricks to target
// unknown op‑codes.
type KILVM04OpCode int

const (
	OpAdd KILVM04OpCode = iota
	OpSub
	OpMul
	OpDiv
	OpMask
)

// KILVM04Instruction models an immutable operation executed by the
// reference virtual machine. All operands are zero‑indexed
// register identifiers – only 0 and 1 are allowed.
// Any attempt to reference an out‑of‑range register or
// opcode results in an KILVM04ErrInvalidProgram.
//
// The instruction snapshot semantics mean that all source
// operands are evaluated against the register values *prior*
// to the instruction being executed.
//
// KILVM04Instruction.
type KILVM04Instruction struct {
	Op  KILVM04OpCode // operation type
	Dst int           // destination register index (0 or 1)
	S0  int           // first source register index
	S1  int           // second source register index
}

// KILVM04RegSet captures the two registers and a definition flag that
// indicates whether each register holds a value or UNKNOWN.
// The UNKNOWN state is represented by Defined=false.
//
// KILVM04RegSet.
type KILVM04RegSet struct {
	Val     [2]float64
	Defined [2]bool
}

var KILVM04ErrInvalidProgram = errors.New("invalid program")

// KILVM04Execute runs a sequence of instructions on the frozen two‑register
// machine.  The machine starts with the values in init and the
// Definition flags provided in init.Defined.  All operands are
// fetched from a snapshot taken before each instruction is applied.
//
// A register becomes UNKNOWN (Defined==false) if any operand is
// UNKNOWN, a math‑nan/infinite propagates, or the operation is
// not supported (e.g. division by zero)
//
// All other errors (out‑of‑range register indices or opcodes)
// result in KILVM04ErrInvalidProgram.
//
// The function returns the final register set and nil error on
// success.
func KILVM04Execute(prog []KILVM04Instruction, init KILVM04RegSet) (KILVM04RegSet, error) {
	// Validate all instructions up front to avoid partially applied state
	for _, ins := range prog {
		if ins.Dst < 0 || ins.Dst > 1 || ins.S0 < 0 || ins.S0 > 1 || ins.S1 < 0 || ins.S1 > 1 {
			return KILVM04RegSet{}, KILVM04ErrInvalidProgram
		}
		if ins.Op < OpAdd || ins.Op > OpMask {
			return KILVM04RegSet{}, KILVM04ErrInvalidProgram
		}
	}

	regs := init
	// snapshot for operands
	var snap [2]float64
	var known [2]bool
	for _, ins := range prog {
		// capture snapshot
		for i := 0; i < 2; i++ {
			if regs.Defined[i] {
				snap[i] = regs.Val[i]
				known[i] = true
			} else {
				known[i] = false
			}
		}
		// recover operands
		var a, b float64
		if known[ins.S0] {
			a = snap[ins.S0]
		}
		if known[ins.S1] {
			b = snap[ins.S1]
		}
		var undef bool
		var res float64
		if !known[ins.S0] || !known[ins.S1] {
			undef = true
		} else {
			switch ins.Op {
			case OpAdd:
				res = a + b
			case OpSub:
				res = a - b
			case OpMul:
				res = a * b
			case OpDiv:
				if b == 0.0 || math.IsNaN(b) || math.IsNaN(a) {
					undef = true
				} else {
					res = a / b
				}
			case OpMask:
				// Updated: perform bitwise AND on the 32-bit integer representations of the operands
				// Convert operands to int32 via truncation, then AND, and convert back to float64.
				ai := int32(a)
				bi := int32(b)
				res = float64(ai & bi)
			}
		}
		if !undef && !math.IsNaN(res) && !math.IsInf(res, 0) {
			regs.Defined[ins.Dst] = true
			regs.Val[ins.Dst] = res
		} else {
			regs.Defined[ins.Dst] = false
		}
	}
	return regs, nil
}
