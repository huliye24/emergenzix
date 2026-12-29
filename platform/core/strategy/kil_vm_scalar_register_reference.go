package strategy

import (
	"errors"
	"math"
	"time"
)

// KILVM04 is a two-register reference for frozen synthetic fixtures only.
// It is not a production evaluator. Markers, units, versions, resource limits
// and source availability must be provided by the caller's frozen plan.
const (
	KILVM04MaxSteps         = 4096
	KILVM04MaxInputs        = 4096
	KILVM04MaxIdentityBytes = 128
	KILVM04MaxUnitExponent  = 16
)

type KILVM04OpCode uint8

const (
	KILVM04OpAdd KILVM04OpCode = iota
	KILVM04OpSub
	KILVM04OpMul
	KILVM04OpDiv
	KILVM04OpMask
	KILVM04OpStart
	KILVM04OpEnd
)

// KILVM04Unit is an explicit dimensional signature (price, quantity, seconds).
// The zero vector is dimensionless. Each exponent is bounded.
type KILVM04Unit struct {
	Price    int8
	Quantity int8
	Seconds  int8
}

type KILVM04SourceKind uint8

const (
	KILVM04SourceObservation KILVM04SourceKind = iota + 1
	KILVM04SourceFrozenKernel
)

// KILVM04Input is caller-supplied data, including a temporal kernel's frozen
// result if needed. No callback or external computation is invoked. Missing
// inputs have Present=false; availability after Cutoff is explicitly UNKNOWN.
type KILVM04Input struct {
	ID          string
	Kind        KILVM04SourceKind
	EventAt     time.Time
	AvailableAt time.Time
	Unit        KILVM04Unit
	Present     bool
	Value       float64
}

type KILVM04OperandKind uint8

const (
	KILVM04OperandInput KILVM04OperandKind = iota + 1
	KILVM04OperandRegister
)

// KILVM04Operand identifies an input by its frozen index, or a register by
// index AND exact definition version. Input operands must have Version=0.
type KILVM04Operand struct {
	Kind    KILVM04OperandKind
	Index   int
	Version uint64
}

// KILVM04Instruction's operand order is semantic. Dst is the expected output
// register in the frozen plan and must agree with the implicit allocation rule.
// Unit is the expected output signature; it is verified rather than trusted.
type KILVM04Instruction struct {
	Op   KILVM04OpCode
	Dst  int
	S0   KILVM04Operand
	S1   KILVM04Operand
	Unit KILVM04Unit
}

type KILVM04Plan struct {
	Program    []KILVM04Instruction
	Inputs     []KILVM04Input
	Cutoff     time.Time
	MaxSteps   int
	MaxInputs  int
	ResultUnit KILVM04Unit
}

type KILVM04Reason uint8

const (
	KILVM04Known KILVM04Reason = iota + 1
	KILVM04Missing
	KILVM04Late
	KILVM04Domain
)

// KILVM04Slot distinguishes empty, defined UNKNOWN, and defined known
// registers. UNKNOWN contains NaN and must never be interpreted as zero.
type KILVM04Slot struct {
	Occupied bool
	Known    bool
	Version  uint64
	Value    float64
	Unit     KILVM04Unit
	Reason   KILVM04Reason
}

type KILVM04RegSet struct {
	Slots [2]KILVM04Slot
}

var KILVM04ErrInvalidProgram = errors.New("KILVM04: invalid frozen program")

func KILVM04Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func KILVM04ValidTime(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Year() >= 1 && t.Year() <= 9999
}

func KILVM04ValidUnit(u KILVM04Unit) bool {
	for _, e := range [...]int8{u.Price, u.Quantity, u.Seconds} {
		if e < -KILVM04MaxUnitExponent || e > KILVM04MaxUnitExponent {
			return false
		}
	}
	return true
}

func KILVM04ResultUnit(op KILVM04OpCode, a, b KILVM04Unit) (KILVM04Unit, bool) {
	if !KILVM04ValidUnit(a) || !KILVM04ValidUnit(b) {
		return KILVM04Unit{}, false
	}
	switch op {
	case KILVM04OpAdd, KILVM04OpSub:
		return a, a == b
	case KILVM04OpMask:
		return KILVM04Unit{}, a == (KILVM04Unit{}) && b == (KILVM04Unit{})
	case KILVM04OpMul, KILVM04OpDiv:
		sign := 1
		if op == KILVM04OpDiv {
			sign = -1
		}
		av := [...]int8{a.Price, a.Quantity, a.Seconds}
		bv := [...]int8{b.Price, b.Quantity, b.Seconds}
		var out [3]int8
		for i := range av {
			e := int(av[i]) + sign*int(bv[i])
			if e < -KILVM04MaxUnitExponent || e > KILVM04MaxUnitExponent {
				return KILVM04Unit{}, false
			}
			out[i] = int8(e)
		}
		return KILVM04Unit{Price: out[0], Quantity: out[1], Seconds: out[2]}, true
	default:
		return KILVM04Unit{}, false
	}
}

func KILVM04Unknown(u KILVM04Unit, reason KILVM04Reason) KILVM04Slot {
	return KILVM04Slot{Occupied: true, Unit: u, Reason: reason, Value: math.NaN()}
}

func kilVM04Read(ref KILVM04Operand, p KILVM04Plan, regs KILVM04RegSet) (KILVM04Slot, bool) {
	switch ref.Kind {
	case KILVM04OperandRegister:
		if ref.Index < 0 || ref.Index > 1 || ref.Version == 0 {
			return KILVM04Slot{}, false
		}
		s := regs.Slots[ref.Index]
		return s, s.Occupied && s.Version == ref.Version
	case KILVM04OperandInput:
		if ref.Index < 0 || ref.Index >= len(p.Inputs) || ref.Version != 0 {
			return KILVM04Slot{}, false
		}
		src := p.Inputs[ref.Index]
		if src.AvailableAt.After(p.Cutoff) {
			return KILVM04Unknown(src.Unit, KILVM04Late), true
		}
		if !src.Present {
			return KILVM04Unknown(src.Unit, KILVM04Missing), true
		}
		if !KILVM04Finite(src.Value) {
			return KILVM04Unknown(src.Unit, KILVM04Domain), true
		}
		return KILVM04Slot{Occupied: true, Known: true, Value: src.Value, Unit: src.Unit, Reason: KILVM04Known}, true
	default:
		return KILVM04Slot{}, false
	}
}

func kilVM04Apply(op KILVM04OpCode, a, b KILVM04Slot, u KILVM04Unit) KILVM04Slot {
	if !a.Known {
		return KILVM04Unknown(u, a.Reason)
	}
	if !b.Known {
		return KILVM04Unknown(u, b.Reason)
	}
	x, y := a.Value, b.Value
	var v float64
	switch op {
	case KILVM04OpAdd:
		v = x + y
	case KILVM04OpSub:
		v = x - y
	case KILVM04OpMul:
		v = x * y
	case KILVM04OpDiv:
		if y == 0 { // also rejects signed zero
			return KILVM04Unknown(u, KILVM04Domain)
		}
		v = x / y
	case KILVM04OpMask:
		// Exact integer bitwise AND; no truncation, nonfinite conversion,
		// out-of-range narrowing or implicit dimensional coercion.
		const low, high = -2147483648, 2147483647
		if x < low || x > high || y < low || y > high || math.Trunc(x) != x || math.Trunc(y) != y {
			return KILVM04Unknown(u, KILVM04Domain)
		}
		v = float64(int32(x) & int32(y))
	default:
		return KILVM04Unknown(u, KILVM04Domain)
	}
	if !KILVM04Finite(v) {
		return KILVM04Unknown(u, KILVM04Domain)
	}
	return KILVM04Slot{Occupied: true, Known: true, Value: v, Unit: u, Reason: KILVM04Known}
}

func kilVM04Destination(a, b KILVM04Operand, regs KILVM04RegSet) (dst int, clearReg1 bool, ok bool) {
	// Read references are already validated against the pre-instruction state.
	ar := a.Kind == KILVM04OperandRegister
	br := b.Kind == KILVM04OperandRegister
	switch {
	case ar && br && a.Index != b.Index:
		return 0, true, true
	case ar:
		return a.Index, false, true
	case br:
		return b.Index, false, true
	default:
		for i := range regs.Slots {
			if !regs.Slots[i].Occupied {
				return i, false, true
			}
		}
		return 0, false, false
	}
}

func KILVM04Marker(ins KILVM04Instruction, op KILVM04OpCode) bool {
	return ins == (KILVM04Instruction{Op: op})
}

// KILVM04Execute applies strict Start/End, bounded synthetic inputs and exact
// two-register allocation. An invalid structure, unit, version or declaration
// returns an empty result with error even after earlier valid steps. Domain
// failures propagate an occupied UNKNOWN result instead of a numeric answer.
// Versions equal the (positive) instruction ordinal after the sole Start.
func KILVM04Execute(p KILVM04Plan) (KILVM04RegSet, error) {
	var zero KILVM04RegSet
	n := len(p.Program)
	if p.MaxSteps < 3 || p.MaxSteps > KILVM04MaxSteps || p.MaxInputs < 1 || p.MaxInputs > KILVM04MaxInputs ||
		n < 3 || n > p.MaxSteps || len(p.Inputs) > p.MaxInputs || !KILVM04ValidTime(p.Cutoff) ||
		!KILVM04ValidUnit(p.ResultUnit) || !KILVM04Marker(p.Program[0], KILVM04OpStart) ||
		!KILVM04Marker(p.Program[n-1], KILVM04OpEnd) {
		return zero, KILVM04ErrInvalidProgram
	}
	seen := make(map[string]struct{}, len(p.Inputs))
	for _, src := range p.Inputs {
		if len(src.ID) == 0 || len(src.ID) > KILVM04MaxIdentityBytes ||
			(src.Kind != KILVM04SourceObservation && src.Kind != KILVM04SourceFrozenKernel) ||
			!KILVM04ValidTime(src.EventAt) || !KILVM04ValidTime(src.AvailableAt) ||
			src.AvailableAt.Before(src.EventAt) || !KILVM04ValidUnit(src.Unit) {
			return zero, KILVM04ErrInvalidProgram
		}
		if _, duplicate := seen[src.ID]; duplicate {
			return zero, KILVM04ErrInvalidProgram
		}
		seen[src.ID] = struct{}{}
	}
	regs := zero
	for i := 1; i < n-1; i++ {
		ins := p.Program[i]
		if ins.Op > KILVM04OpMask || ins.Dst < 0 || ins.Dst > 1 {
			return zero, KILVM04ErrInvalidProgram
		}
		// Both operands come from the same by-value pre-instruction snapshot.
		a, aOK := kilVM04Read(ins.S0, p, regs)
		b, bOK := kilVM04Read(ins.S1, p, regs)
		if !aOK || !bOK {
			return zero, KILVM04ErrInvalidProgram
		}
		u, unitOK := KILVM04ResultUnit(ins.Op, a.Unit, b.Unit)
		dst, clear, dstOK := kilVM04Destination(ins.S0, ins.S1, regs)
		if !unitOK || ins.Unit != u || !dstOK || ins.Dst != dst {
			return zero, KILVM04ErrInvalidProgram
		}
		out := kilVM04Apply(ins.Op, a, b, u)
		out.Version = uint64(i)
		regs.Slots[dst] = out
		if clear {
			regs.Slots[1] = KILVM04Slot{}
		}
	}
	if !regs.Slots[0].Occupied || regs.Slots[1].Occupied || regs.Slots[0].Unit != p.ResultUnit {
		return zero, KILVM04ErrInvalidProgram
	}
	return regs, nil
}
