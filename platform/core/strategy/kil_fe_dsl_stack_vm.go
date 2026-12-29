package strategy

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

// The legacy sentinel names are retained for source compatibility.
var (
	ErrStackOverflow       = errors.New("stack overflow")
	ErrStackUnderflow      = errors.New("stack underflow")
	ErrUnknownOpcode       = errors.New("unknown opcode")
	ErrMissingCallback     = errors.New("missing callback")
	ErrStepBudgetExceeded  = errors.New("step budget exceeded")
	KILFEDSLVMV0ErrProgram = errors.New("invalid marked program")
	KILFEDSLVMV0ErrShape   = errors.New("invalid instruction shape")
	KILFEDSLVMV0ErrType    = errors.New("invalid value kind or dimensions")
	KILFEDSLVMV0ErrBudget  = errors.New("invalid or exceeded vector/work budget")
	KILFEDSLVMV0ErrTime    = errors.New("invalid observation time or ordering")
)

const (
	KILFEDSLVMV0MaxBound = 4096
	KILFEDSLVMV0MaxWork  = 65536
	KILFEDSLVMV0Numeric  = "number"
	KILFEDSLVMV0Boolean  = "bool"
)

// KILFEDSLVMV0Unit is a small dimensional exponent vector. Addition,
// subtraction and comparisons require identical units; multiplication and
// division add/subtract exponents. A zero vector is dimensionless.
type KILFEDSLVMV0Unit struct {
	Price, Quantity, Time int8
}

// KILFEDSLVMV0Value carries explicit knownness; a missing value is not zero.
// Boolean results cannot enter numeric arithmetic.
type KILFEDSLVMV0Value struct {
	Kind   string
	Unit   KILFEDSLVMV0Unit
	Known  bool
	Number float64
	Bool   bool
}

// KILFEDSLVMV0Observation timestamps are caller-frozen positive ticks in one
// declared time scale. Event <= Available must hold; Available > Decision
// is unknown rather than an observation that may leak into a past decision.
type KILFEDSLVMV0Observation struct {
	Value            KILFEDSLVMV0Value
	Event, Available int64
}

type KILFEDSLVMV0Instruction struct {
	Op     string
	Value  KILFEDSLVMV0Value // literal value, or read type/unit declaration (unknown)
	Input  string            // only for read or temporal
	Kernel string            // only for temporal
	Window int               // only for temporal
}

// KILFEDSLVMV0Kernel is a caller-trusted deterministic fixture, not source
// code read from a proposed program. The VM validates its signature and
// supplies a private finite vector known at Decision. Kernel purity and its
// algorithm's independent acceptance remain caller obligations.
type KILFEDSLVMV0Kernel struct {
	InputUnit, OutputUnit KILFEDSLVMV0Unit
	Apply                 func([]float64) (float64, error)
}

type KILFEDSLVMV0Config struct {
	MaxSteps, MaxStack, MaxVector int
	Decision                      int64
}

func KILFEDSLVMV0Finite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}

func KILFEDSLVMV0UnitOK(u KILFEDSLVMV0Unit) bool {
	return u.Price >= -8 && u.Price <= 8 && u.Quantity >= -8 && u.Quantity <= 8 && u.Time >= -8 && u.Time <= 8
}

func KILFEDSLVMV0Normalize(v KILFEDSLVMV0Value) (KILFEDSLVMV0Value, error) {
	switch v.Kind {
	case KILFEDSLVMV0Numeric:
		if !KILFEDSLVMV0UnitOK(v.Unit) || v.Bool {
			return KILFEDSLVMV0Value{}, KILFEDSLVMV0ErrType
		}
		if !v.Known || !KILFEDSLVMV0Finite(v.Number) {
			v.Known, v.Number = false, 0
		}
	case KILFEDSLVMV0Boolean:
		if v.Unit != (KILFEDSLVMV0Unit{}) || v.Number != 0 {
			return KILFEDSLVMV0Value{}, KILFEDSLVMV0ErrType
		}
		if !v.Known {
			v.Bool = false
		}
	default:
		return KILFEDSLVMV0Value{}, KILFEDSLVMV0ErrType
	}
	return v, nil
}

func KILFEDSLVMV0Binary(op string, a, b KILFEDSLVMV0Value) (KILFEDSLVMV0Value, error) {
	var err error
	a, err = KILFEDSLVMV0Normalize(a)
	if err != nil {
		return KILFEDSLVMV0Value{}, err
	}
	b, err = KILFEDSLVMV0Normalize(b)
	if err != nil {
		return KILFEDSLVMV0Value{}, err
	}
	if a.Kind != KILFEDSLVMV0Numeric || b.Kind != KILFEDSLVMV0Numeric {
		return KILFEDSLVMV0Value{}, KILFEDSLVMV0ErrType
	}
	out := KILFEDSLVMV0Value{Kind: KILFEDSLVMV0Numeric, Unit: a.Unit, Known: a.Known && b.Known}
	switch op {
	case "add", "sub", "lt", "gt", "eq":
		if a.Unit != b.Unit {
			return KILFEDSLVMV0Value{}, KILFEDSLVMV0ErrType
		}
		if op == "lt" || op == "gt" || op == "eq" {
			out.Kind, out.Unit = KILFEDSLVMV0Boolean, KILFEDSLVMV0Unit{}
		}
	case "mul":
		out.Unit = KILFEDSLVMV0Unit{a.Unit.Price + b.Unit.Price, a.Unit.Quantity + b.Unit.Quantity, a.Unit.Time + b.Unit.Time}
	case "div":
		out.Unit = KILFEDSLVMV0Unit{a.Unit.Price - b.Unit.Price, a.Unit.Quantity - b.Unit.Quantity, a.Unit.Time - b.Unit.Time}
	default:
		return KILFEDSLVMV0Value{}, ErrUnknownOpcode
	}
	if !KILFEDSLVMV0UnitOK(out.Unit) {
		return KILFEDSLVMV0Value{}, KILFEDSLVMV0ErrType
	}
	if !out.Known || (op == "div" && b.Number == 0) {
		out.Known = false
		return out, nil
	}
	switch op {
	case "add":
		out.Number = a.Number + b.Number
	case "sub":
		out.Number = a.Number - b.Number
	case "mul":
		out.Number = a.Number * b.Number
	case "div":
		out.Number = a.Number / b.Number
	case "lt":
		out.Bool = a.Number < b.Number
	case "gt":
		out.Bool = a.Number > b.Number
	case "eq":
		out.Bool = a.Number == b.Number
	}
	return KILFEDSLVMV0Normalize(out)
}

func KILFEDSLVMV0NameOK(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_') {
			return false
		}
	}
	return true
}

func KILFEDSLVMV0Shape(i KILFEDSLVMV0Instruction) bool {
	zero := i.Value == (KILFEDSLVMV0Value{})
	switch i.Op {
	case "literal":
		return i.Input == "" && i.Kernel == "" && i.Window == 0
	case "read":
		return !i.Value.Known && i.Value.Number == 0 && !i.Value.Bool && KILFEDSLVMV0NameOK(i.Input) && i.Kernel == "" && i.Window == 0
	case "temporal":
		return zero && KILFEDSLVMV0NameOK(i.Input) && KILFEDSLVMV0NameOK(i.Kernel) && i.Window > 0
	case "start", "end", "add", "sub", "mul", "div", "lt", "gt", "eq":
		return zero && i.Input == "" && i.Kernel == "" && i.Window == 0
	default:
		return false
	}
}

// KILFEDSLVMV0Observe admits only payloads available at the frozen cutoff.
// The expected kind and dimensions are supplied by the program declaration
// (or temporal kernel signature), never inferred from unavailable payloads.
func KILFEDSLVMV0Observe(o KILFEDSLVMV0Observation, decision int64, expected KILFEDSLVMV0Value) (KILFEDSLVMV0Value, error) {
	if decision <= 0 || o.Event <= 0 || o.Available < o.Event {
		return KILFEDSLVMV0Value{}, KILFEDSLVMV0ErrTime
	}
	if expected.Known || expected.Number != 0 || expected.Bool {
		return KILFEDSLVMV0Value{}, KILFEDSLVMV0ErrType
	}
	declared, err := KILFEDSLVMV0Normalize(expected)
	if err != nil {
		return KILFEDSLVMV0Value{}, err
	}
	if o.Available > decision {
		// Do not even validate the future payload. Its kind, unit and malformed
		// contents could otherwise change a prior decision's result/error.
		return declared, nil
	}
	v, err := KILFEDSLVMV0Normalize(o.Value)
	if err != nil {
		return KILFEDSLVMV0Value{}, err
	}
	if v.Kind != declared.Kind || v.Unit != declared.Unit {
		return KILFEDSLVMV0Value{}, KILFEDSLVMV0ErrType
	}
	return v, nil
}

// KILFEDSLVMV0Evaluate is the strict typed, marked evaluator. Inputs map
// names to a single observation for read, or to an exact frozen temporal
// window (no implicit trimming/filling). The temporal kernel registry is the
// explicit allowlist. On error no partial result is returned.
func KILFEDSLVMV0Evaluate(c KILFEDSLVMV0Config, p []KILFEDSLVMV0Instruction, inputs map[string][]KILFEDSLVMV0Observation, kernels map[string]KILFEDSLVMV0Kernel) (KILFEDSLVMV0Value, error) {
	z := KILFEDSLVMV0Value{}
	if c.MaxSteps < 1 || c.MaxSteps > KILFEDSLVMV0MaxBound || c.MaxStack < 1 || c.MaxStack > KILFEDSLVMV0MaxBound || c.MaxVector < 1 || c.MaxVector > KILFEDSLVMV0MaxBound || c.Decision <= 0 || len(inputs) > KILFEDSLVMV0MaxBound || len(kernels) > KILFEDSLVMV0MaxBound {
		return z, KILFEDSLVMV0ErrBudget
	}
	if len(p) < 3 || p[0].Op != "start" || p[len(p)-1].Op != "end" {
		return z, KILFEDSLVMV0ErrProgram
	}
	if len(p) > c.MaxSteps {
		return z, ErrStepBudgetExceeded
	}
	// Validate the whole opcode/marker shape and fixed stack effect before
	// invoking any fixture callback. Steps include both boundary markers.
	depth := 0
	for n, i := range p {
		if !KILFEDSLVMV0Shape(i) {
			return z, KILFEDSLVMV0ErrShape
		}
		if n == 0 || n == len(p)-1 {
			continue
		}
		switch i.Op {
		case "start", "end":
			return z, KILFEDSLVMV0ErrProgram
		case "literal", "read", "temporal":
			depth++
			if i.Window > c.MaxVector {
				return z, KILFEDSLVMV0ErrBudget
			}
		default:
			if depth < 2 {
				return z, ErrStackUnderflow
			}
			depth--
		}
		if depth > c.MaxStack {
			return z, ErrStackOverflow
		}
	}
	if depth != 1 {
		return z, KILFEDSLVMV0ErrProgram
	}
	stack := make([]KILFEDSLVMV0Value, 0, c.MaxStack)
	work := len(p)
	for _, i := range p[1 : len(p)-1] {
		var v KILFEDSLVMV0Value
		var err error
		switch i.Op {
		case "literal":
			v, err = KILFEDSLVMV0Normalize(i.Value)
		case "read":
			v, err = KILFEDSLVMV0Normalize(i.Value)
			if err != nil {
				return z, err
			}
			rows := inputs[i.Input]
			if len(rows) == 0 {
				break // declaration supplies explicit UNKNOWN type and units
			}
			if len(rows) != 1 {
				return z, KILFEDSLVMV0ErrShape
			}
			x, e := KILFEDSLVMV0Observe(rows[0], c.Decision, v)
			if e != nil {
				return z, e
			}
			v = x
		case "temporal":
			k, ok := kernels[i.Kernel]
			if !ok || k.Apply == nil {
				return z, ErrMissingCallback
			}
			if !KILFEDSLVMV0UnitOK(k.InputUnit) || !KILFEDSLVMV0UnitOK(k.OutputUnit) {
				return z, KILFEDSLVMV0ErrType
			}
			rows := inputs[i.Input]
			if len(rows) > c.MaxVector || len(rows) > KILFEDSLVMV0MaxWork-work {
				return z, KILFEDSLVMV0ErrBudget
			}
			work += len(rows)
			v = KILFEDSLVMV0Value{Kind: KILFEDSLVMV0Numeric, Unit: k.OutputUnit}
			if len(rows) > i.Window {
				return z, KILFEDSLVMV0ErrShape
			}
			vec := make([]float64, 0, len(rows))
			// An incomplete window can never reach the kernel. Existing rows
			// are still validated for time, and only eligible payloads for type
			// and dimensions.
			known := len(rows) == i.Window
			expected := KILFEDSLVMV0Value{Kind: KILFEDSLVMV0Numeric, Unit: k.InputUnit}
			for n, row := range rows {
				if n > 0 && row.Event <= rows[n-1].Event {
					return z, KILFEDSLVMV0ErrTime
				}
				x, e := KILFEDSLVMV0Observe(row, c.Decision, expected)
				if e != nil {
					return z, e
				}
				if !x.Known {
					known = false
				}
				vec = append(vec, x.Number)
			}
			if known {
				v.Number, err = k.Apply(vec)
				v.Known = err == nil && KILFEDSLVMV0Finite(v.Number)
				if !v.Known {
					v.Number = 0
				}
			}
		default:
			n := len(stack)
			v, err = KILFEDSLVMV0Binary(i.Op, stack[n-2], stack[n-1])
			stack = stack[:n-2]
		}
		if err != nil {
			return z, err
		}
		stack = append(stack, v)
	}
	return stack[0], nil
}

// KILFEDSLVMV0 is the historical string adapter for dimensionless synthetic
// scalar fixtures. It does not accept timed data. New callers requiring point-
// in-time inputs, declared units, or a single final result use Evaluate above.
// Existing multi-value stack and cb:name snapshot semantics remain available.
type KILFEDSLVMV0 struct {
	stack              []float64
	maxDepth, maxSteps int
	callbacks          map[string]func([]float64) float64
	valid              bool
}

func NewKILFEDSLVMV0(maxDepth, maxSteps int, callbacks map[string]func([]float64) float64) *KILFEDSLVMV0 {
	v := &KILFEDSLVMV0{maxDepth: maxDepth, maxSteps: maxSteps}
	v.valid = maxDepth > 0 && maxDepth <= KILFEDSLVMV0MaxBound && maxSteps > 0 && maxSteps <= KILFEDSLVMV0MaxBound && len(callbacks) <= KILFEDSLVMV0MaxBound
	if v.valid {
		v.callbacks = make(map[string]func([]float64) float64, len(callbacks))
		for k, f := range callbacks {
			if !KILFEDSLVMV0NameOK(k) || f == nil {
				v.valid = false
				break
			}
			v.callbacks[k] = f
		}
	}
	return v
}

func (v *KILFEDSLVMV0) Execute(instrs []string) error {
	if v == nil {
		return KILFEDSLVMV0ErrBudget
	}
	v.stack = nil
	if !v.valid {
		return KILFEDSLVMV0ErrBudget
	}
	if len(instrs) > v.maxSteps {
		return ErrStepBudgetExceeded
	}
	if len(instrs) == 0 {
		return KILFEDSLVMV0ErrProgram
	}
	st := make([]KILFEDSLVMV0Value, 0, v.maxDepth)
	marked := strings.EqualFold(strings.TrimSpace(instrs[0]), "start") || strings.EqualFold(strings.TrimSpace(instrs[len(instrs)-1]), "end")
	if marked && (len(instrs) < 3 || !strings.EqualFold(strings.TrimSpace(instrs[0]), "start") || !strings.EqualFold(strings.TrimSpace(instrs[len(instrs)-1]), "end")) {
		return KILFEDSLVMV0ErrProgram
	}
	work := len(instrs)
	for n, raw := range instrs {
		if len(raw) > 128 {
			return KILFEDSLVMV0ErrShape
		}
		parts := strings.Fields(raw)
		if len(parts) == 0 {
			return KILFEDSLVMV0ErrShape
		}
		op := strings.ToLower(parts[0])
		if op == "start" || op == "end" {
			if !marked || len(parts) != 1 || (op == "start" && n != 0) || (op == "end" && n != len(instrs)-1) {
				return KILFEDSLVMV0ErrProgram
			}
			continue
		}
		var x KILFEDSLVMV0Value
		switch op {
		case "push":
			if len(parts) != 2 {
				return KILFEDSLVMV0ErrShape
			}
			var err error
			x = KILFEDSLVMV0Value{Kind: KILFEDSLVMV0Numeric, Known: true}
			x.Number, err = strconv.ParseFloat(parts[1], 64)
			if err != nil {
				return err
			}
			x, err = KILFEDSLVMV0Normalize(x)
			if err != nil {
				return err
			}
		case "add", "sub", "mul", "div", "lt", "gt", "eq":
			if len(parts) != 1 {
				return KILFEDSLVMV0ErrShape
			}
			k := len(st)
			if k < 2 {
				return ErrStackUnderflow
			}
			var err error
			x, err = KILFEDSLVMV0Binary(op, st[k-2], st[k-1])
			if err != nil {
				return err
			}
			st = st[:k-2]
		default:
			if len(parts) != 1 || !strings.HasPrefix(op, "cb:") {
				return ErrUnknownOpcode
			}
			f, ok := v.callbacks[strings.TrimPrefix(op, "cb:")]
			if !ok {
				return ErrMissingCallback
			}
			if len(st) == 0 {
				return ErrStackUnderflow
			}
			if len(st) >= v.maxDepth {
				return ErrStackOverflow
			}
			if len(st) > KILFEDSLVMV0MaxWork-work {
				return KILFEDSLVMV0ErrBudget
			}
			work += len(st)
			vec := make([]float64, len(st))
			known := true
			for j, u := range st {
				if u.Kind != KILFEDSLVMV0Numeric || u.Unit != (KILFEDSLVMV0Unit{}) {
					return KILFEDSLVMV0ErrType
				}
				known = known && u.Known
				vec[j] = u.Number
			}
			x = KILFEDSLVMV0Value{Kind: KILFEDSLVMV0Numeric}
			if known {
				x.Number = f(vec)
				x.Known = KILFEDSLVMV0Finite(x.Number)
				if !x.Known {
					x.Number = 0
				}
			}
		}
		if len(st) >= v.maxDepth {
			return ErrStackOverflow
		}
		st = append(st, x)
	}
	if marked && len(st) != 1 {
		return KILFEDSLVMV0ErrProgram
	}
	v.stack = make([]float64, len(st))
	for i, x := range st {
		if !x.Known {
			v.stack[i] = math.NaN()
		} else if x.Kind == KILFEDSLVMV0Boolean {
			if x.Bool {
				v.stack[i] = 1
			}
		} else {
			v.stack[i] = x.Number
		}
	}
	return nil
}

func (v *KILFEDSLVMV0) Stack() []float64 {
	if v == nil {
		return nil
	}
	return append([]float64(nil), v.stack...)
}
