package strategy

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

// KILFEDSLVMV0 is a bounded typed stack virtual machine for deterministic evaluation
// of validated formula instructions. The suffix V0 guarantees uniqueness for this
// version of the exported API.
//
// The VM supports a limited set of arithmetic and comparison operations on scalar
// float64 values, enforces stack depth limits, step budget limits, and forbids
// silent coercions or zero‑fill. Unknown or invalid operations result in a
// math.NaN value that propagates through subsequent computations.
//
// Callbacks can be supplied by the caller for domain‑specific kernels.
// They receive a copy of the current stack and must return a scalar float64
// result.
//
// Errors are returned for stack underflow/overflow, unknown opcodes, missing
// callbacks, and step budget exhaustion.

// Error sentinel values.
var (
	ErrStackOverflow      = errors.New("stack overflow")
	ErrStackUnderflow     = errors.New("stack underflow")
	ErrUnknownOpcode      = errors.New("unknown opcode")
	ErrMissingCallback    = errors.New("missing callback")
	ErrStepBudgetExceeded = errors.New("step budget exceeded")
)

type KILFEDSLVMV0 struct {
	stack     []float64
	maxDepth  int
	maxSteps  int
	callbacks map[string]func([]float64) float64
}

func NewKILFEDSLVMV0(maxDepth, maxSteps int, callbacks map[string]func([]float64) float64) *KILFEDSLVMV0 {
	return &KILFEDSLVMV0{
		stack:     make([]float64, 0, maxDepth),
		maxDepth:  maxDepth,
		maxSteps:  maxSteps,
		callbacks: callbacks,
	}
}

func (v *KILFEDSLVMV0) Execute(instrs []string) error {
	steps := 0
	for _, raw := range instrs {
		if steps >= v.maxSteps {
			return ErrStepBudgetExceeded
		}
		steps++
		r := strings.TrimSpace(raw)
		if r == "" {
			continue
		}
		parts := strings.Fields(r)
		op := strings.ToLower(parts[0])
		switch op {
		case "push":
			if len(parts) != 2 {
				return ErrUnknownOpcode
			}
			if len(v.stack) >= v.maxDepth {
				return ErrStackOverflow
			}
			val, err := strconv.ParseFloat(parts[1], 64)
			if err != nil {
				return err
			}
			v.stack = append(v.stack, val)
		case "add", "sub", "mul", "div", "lt", "gt", "eq":
			if err := v.binaryOp(op); err != nil {
				return err
			}
		default:
			if strings.HasPrefix(op, "cb:") {
				name := strings.TrimPrefix(op, "cb:")
				fn, ok := v.callbacks[name]
				if !ok {
					return ErrMissingCallback
				}
				if len(v.stack) == 0 {
					return ErrStackUnderflow
				}
				stackCopy := make([]float64, len(v.stack))
				copy(stackCopy, v.stack)
				res := fn(stackCopy)
				if len(v.stack) >= v.maxDepth {
					return ErrStackOverflow
				}
				v.stack = append(v.stack, res)
			} else {
				return ErrUnknownOpcode
			}
		}
	}
	return nil
}

func (v *KILFEDSLVMV0) binaryOp(op string) error {
	if len(v.stack) < 2 {
		return ErrStackUnderflow
	}
	b := v.stack[len(v.stack)-1]
	a := v.stack[len(v.stack)-2]
	v.stack = v.stack[:len(v.stack)-2]

	var res float64
	switch op {
	case "add":
		if math.IsNaN(a) || math.IsNaN(b) {
			res = math.NaN()
		} else {
			res = a + b
		}
	case "sub":
		if math.IsNaN(a) || math.IsNaN(b) {
			res = math.NaN()
		} else {
			res = a - b
		}
	case "mul":
		if math.IsNaN(a) || math.IsNaN(b) {
			res = math.NaN()
		} else {
			res = a * b
		}
	case "div":
		if math.IsNaN(a) || math.IsNaN(b) {
			res = math.NaN()
		} else if b == 0 {
			res = math.NaN()
		} else {
			res = a / b
		}
	case "lt":
		if math.IsNaN(a) || math.IsNaN(b) {
			res = math.NaN()
		} else if a < b {
			res = 1
		} else {
			res = 0
		}
	case "gt":
		if math.IsNaN(a) || math.IsNaN(b) {
			res = math.NaN()
		} else if a > b {
			res = 1
		} else {
			res = 0
		}
	case "eq":
		if math.IsNaN(a) || math.IsNaN(b) {
			res = math.NaN()
		} else if a == b {
			res = 1
		} else {
			res = 0
		}
	}
	if len(v.stack) >= v.maxDepth {
		return ErrStackOverflow
	}
	v.stack = append(v.stack, res)
	return nil
}

func (v *KILFEDSLVMV0) Stack() []float64 {
	cp := make([]float64, len(v.stack))
	copy(cp, v.stack)
	return cp
}
