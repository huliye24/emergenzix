package strategy

import (
	"errors"
	"fmt"
)

// KILMT01Opcode represents the operation codes of the register-based IR.
// The ordinal values have fixed meaning; adding new opcodes must preserve
// backwards compatibility.
// The numbering also allows a stable ID mapping during serialization.
//
// All arithmetic operates on int64 to avoid overflow.
type KILMT01Opcode int

const (
	// 0: Add two registers and store into output register.
	KILMT01OpAdd KILMT01Opcode = iota
	// 1: Subtract second register from first.
	KILMT01OpSub
	// 2: Multiply two registers.
	KILMT01OpMul
	// 3: Integer divide first by second.
	KILMT01OpDiv
	// 4: Constant value; operand 0 must be a literal.
	KILMT01OpConst
)

// KILMT01OperandType identifies the type of an operand.
// Only two kinds are needed for the current scope: register reference
// or a literal constant.
type KILMT01OperandType int

const (
	KILMT01OperandReg KILMT01OperandType = iota
	KILMT01OperandLiteral
)

// KILMT01Operand holds either a register reference or a literal value.
// The I32 field is used for either the register ID (when type==Reg)
// or the literal integer (when type==Literal).
// Only 64‑bit signed integers are used to implement arithmetic.
type KILMT01Operand struct {
	Type KILMT01OperandType
	I32  int64
}

// KILMT01Instruction describes a single instruction in the IR.
// OutputReg holds the destination register ID. The ResultVersion reflects
// the sequence ordering; it is simply the instruction index + 1 for the
// current implementation. This field is exported for tests.
//
// The struct is deliberately lightweight and avoids any dynamic behavior.
// All validation is performed by the KILMT01ExecuteSequence helper.
type KILMT01Instruction struct {
	Op            KILMT01Opcode
	Operands      []KILMT01Operand
	OutputReg     int
	ResultVersion int
}

// KILMT01OpcodeArity returns the expected number of operands for a given opcode.
func KILMT01OpcodeArity(op KILMT01Opcode) int {
	switch op {
	case KILMT01OpAdd, KILMT01OpSub, KILMT01OpMul, KILMT01OpDiv:
		return 2
	case KILMT01OpConst:
		return 1
	default:
		return -1
	}
}

// Validate verifies the instruction's structural correctness.
// It does *not* perform semantic checks such as register liveness
// or arity beyond the opcode definition.
func (i *KILMT01Instruction) Validate() error {
	if i == nil {
		return errors.New("nil instruction")
	}
	if arity := KILMT01OpcodeArity(i.Op); arity < 0 {
		return fmt.Errorf("unknown opcode: %d", i.Op)
	} else if len(i.Operands) != arity {
		return fmt.Errorf("opcode %d expected %d operands, got %d", i.Op, arity, len(i.Operands))
	}
	// Register operand bounds will be checked later during execution.
	return nil
}

// KILMT01ExecuteSequence runs a linear list of instructions and returns the final register values.
// It validates the program for the following:
//   - maximum instruction count (maxInstrs)
//   - maximum register count (maxRegs)
//   - invalid opcodes or arity mismatches
//   - register references out of range
//   - read-before-write (reference to a register that has not a value yet)
//   - integer divide by zero
//   - overflow is not checked – Go int64 handles it via wrap‑around.
//
// Any error stops execution.
func KILMT01ExecuteSequence(instrs []KILMT01Instruction, maxRegs int, maxInstrs int) (map[int]int64, error) {
	if len(instrs) > maxInstrs {
		return nil, fmt.Errorf("instruction count %d exceeds maximum %d", len(instrs), maxInstrs)
	}

	// Register state: map register id -> current value.
	regs := make(map[int]int64)

	for idx, ins := range instrs {
		// Validate opcode arity quickly.
		if err := ins.Validate(); err != nil {
			return nil, fmt.Errorf("instruction %d: %w", idx, err)
		}

		// Check register bounds for output.
		if ins.OutputReg < 0 || ins.OutputReg >= maxRegs {
			return nil, fmt.Errorf("instruction %d: output register %d out of bounds [0,%d)", idx, ins.OutputReg, maxRegs)
		}

		// Resolve operands.
		args := make([]int64, len(ins.Operands))
		for j, op := range ins.Operands {
			switch op.Type {
			case KILMT01OperandReg:
				reg := int(op.I32)
				if reg < 0 || reg >= maxRegs {
					return nil, fmt.Errorf("instruction %d: operand register %d out of bounds", idx, reg)
				}
				val, ok := regs[reg]
				if !ok {
					return nil, fmt.Errorf("instruction %d: read-before-write on register %d", idx, reg)
				}
				args[j] = val
			case KILMT01OperandLiteral:
				args[j] = op.I32
			default:
				return nil, fmt.Errorf("instruction %d: unknown operand type %d", idx, op.Type)
			}
		}

		var result int64
		switch ins.Op {
		case KILMT01OpAdd:
			result = args[0] + args[1]
		case KILMT01OpSub:
			result = args[0] - args[1]
		case KILMT01OpMul:
			result = args[0] * args[1]
		case KILMT01OpDiv:
			if args[1] == 0 {
				return nil, fmt.Errorf("instruction %d: divide by zero", idx)
			}
			result = args[0] / args[1]
		case KILMT01OpConst:
			result = args[0]
		default:
			return nil, fmt.Errorf("instruction %d: unimplemented opcode %d", idx, ins.Op)
		}

		// Write to output register.
		regs[ins.OutputReg] = result
	}

	return regs, nil
}

// Example helper to construct an instruction succinctly.
func KILMT01MakeInstruction(op KILMT01Opcode, output int, operands ...KILMT01Operand) KILMT01Instruction {
	return KILMT01Instruction{Op: op, Operands: operands, OutputReg: output, ResultVersion: 0}
}

// Helper to create register operands.
func KILMT01RegOperand(id int) KILMT01Operand {
	return KILMT01Operand{Type: KILMT01OperandReg, I32: int64(id)}
}

// Helper to create literal operands.
func KILMT01LitOperand(val int64) KILMT01Operand {
	return KILMT01Operand{Type: KILMT01OperandLiteral, I32: val}
}
