package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
	"time"
)

const (
	KILVM07MaxSteps     = 1024
	KILVM07MaxFeatures  = 256
	KILVM07MaxName      = 128
	KILVM07Known        = "KNOWN"
	KILVM07Unknown      = "UNKNOWN"
	KILVM07RegisterView = "REGISTER"
	KILVM07ASTView      = "AST_DAG"
	KILVM07RPNView      = "RPN"
)

// KILVM07Step is the normalized, ordered definition in the frozen formula.
// Definitions are 1-based, and operand/feature index 0 means absent. A
// repeated operand denotes the same definition, not two reads of different
// versions. LiteralBits contains the exact IEEE-754 value (including -0).
// Each independently produced trace must normalize its native representation
// to these IDs without algebraic rewrites, reassociation or operand sorting.
type KILVM07Step struct {
	ID          int
	Op          string
	Operands    [2]int
	Feature     int
	LiteralBits uint64
}

type KILVM07Feature struct {
	Name        string
	EventAt     time.Time
	AvailableAt time.Time
	Present     bool
	Bits        uint64
}

type KILVM07Frozen struct {
	DecisionAt time.Time
	Features   []KILVM07Feature
	Steps      []KILVM07Step
}

type KILVM07Value struct {
	Status string
	Bits   uint64
	Reason string
}

type KILVM07TraceStep struct {
	Step  KILVM07Step
	Value KILVM07Value
	// Only REGISTER supplies pre/post register version bindings. Other views
	// must leave both arrays zero. Zero denotes an empty slot, even if a
	// defined value in a nonempty slot is UNKNOWN.
	Before [2]int
	After  [2]int
}

type KILVM07Run struct {
	View             string
	ProgramHash      string
	FeatureHash      string
	AvailabilityHash string
	Trace            []KILVM07TraceStep
	FinalID          int
	Final            KILVM07Value
}

type KILVM07Identity struct {
	ProgramHash      string
	FeatureHash      string
	AvailabilityHash string
}

// KILVM07Report never carries a usable result on HOLD. Step 0 means an
// envelope or identity failure before a particular definition can be located.
type KILVM07Report struct {
	Status string
	View   string
	Step   int
	Reason string
}

func kilVM07Hold(view string, step int, reason string) KILVM07Report {
	return KILVM07Report{Status: "HOLD", View: view, Step: step, Reason: reason}
}

func kilVM07Finite(bits uint64) bool {
	v := math.Float64frombits(bits)
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func kilVM07UTC(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Year() >= 1970 && t.Year() <= 9999 && t.Round(0) == t
}

func kilVM07Name(s string) bool {
	if len(s) == 0 || len(s) > KILVM07MaxName {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}

// kilVM07Hash is deliberately used only on bounded, typed structs/slices
// below; uint64 bit fields preserve signed zero and exact finite values.
func kilVM07Hash(domain string, value any) (string, bool) {
	b, err := json.Marshal(value)
	if err != nil {
		return "", false
	}
	h := sha256.New()
	h.Write([]byte(domain))
	h.Write([]byte{0})
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil)), true
}

func kilVM07Arity(op string) int {
	switch op {
	case "LITERAL", "FEATURE":
		return 0
	case "NEG", "ABS":
		return 1
	case "ADD", "SUB", "MUL", "DIV":
		return 2
	default:
		return -1
	}
}

func KILVM07ValidateFrozen(f KILVM07Frozen) KILVM07Report {
	if !kilVM07UTC(f.DecisionAt) || len(f.Steps) == 0 || len(f.Steps) > KILVM07MaxSteps || len(f.Features) > KILVM07MaxFeatures {
		return kilVM07Hold("FROZEN", 0, "invalid cutoff or input dimensions")
	}
	seen := make(map[string]bool, len(f.Features))
	for _, x := range f.Features {
		if !kilVM07Name(x.Name) || seen[x.Name] {
			return kilVM07Hold("FROZEN", 0, "invalid or repeated feature identity")
		}
		seen[x.Name] = true
		// Both zero timestamps denote a missing observation. A late source may
		// carry timestamps for audit but never its unavailable numeric value.
		if x.EventAt.IsZero() && x.AvailableAt.IsZero() {
			if x.Present || x.Bits != 0 {
				return kilVM07Hold("FROZEN", 0, "missing observation contains data")
			}
			continue
		}
		if !kilVM07UTC(x.EventAt) || !kilVM07UTC(x.AvailableAt) || x.AvailableAt.Before(x.EventAt) || x.EventAt.After(f.DecisionAt) {
			return kilVM07Hold("FROZEN", 0, "invalid feature timestamps")
		}
		if x.Present {
			if x.AvailableAt.After(f.DecisionAt) || !kilVM07Finite(x.Bits) {
				return kilVM07Hold("FROZEN", 0, "late or nonfinite present feature")
			}
		} else if x.Bits != 0 {
			return kilVM07Hold("FROZEN", 0, "masked feature contains data")
		}
	}
	for i, s := range f.Steps {
		id := i + 1
		arity := kilVM07Arity(s.Op)
		if s.ID != id || arity < 0 {
			return kilVM07Hold("FROZEN", id, "invalid definition ID or unsupported opcode")
		}
		for j, v := range s.Operands {
			if j < arity && (v < 1 || v >= id) || j >= arity && v != 0 {
				return kilVM07Hold("FROZEN", id, "invalid ordered operands")
			}
		}
		switch s.Op {
		case "LITERAL":
			if s.Feature != 0 || !kilVM07Finite(s.LiteralBits) {
				return kilVM07Hold("FROZEN", id, "invalid literal")
			}
		case "FEATURE":
			if s.Feature < 1 || s.Feature > len(f.Features) || s.LiteralBits != 0 {
				return kilVM07Hold("FROZEN", id, "invalid feature reference")
			}
		default:
			if s.Feature != 0 || s.LiteralBits != 0 {
				return kilVM07Hold("FROZEN", id, "unexpected terminal payload")
			}
		}
	}
	// A formula may share prior definitions; every definition must be an
	// ancestor of the terminal ID. Reject dead/extra trace definitions.
	used := make([]bool, len(f.Steps)+1)
	used[len(f.Steps)] = true
	for i := len(f.Steps); i > 0; i-- {
		if !used[i] {
			return kilVM07Hold("FROZEN", i, "definition not used by terminal")
		}
		for _, d := range f.Steps[i-1].Operands {
			if d != 0 {
				used[d] = true
			}
		}
	}
	return KILVM07Report{Status: "PASS"}
}

// KILVM07Identities binds the exact ordered formula, visible feature values
// and timestamp/availability mask. Domain labels separate the digests.
func KILVM07Identities(f KILVM07Frozen) (KILVM07Identity, KILVM07Report) {
	if r := KILVM07ValidateFrozen(f); r.Status != "PASS" {
		return KILVM07Identity{}, r
	}
	type KILVM07FeatureIdentity struct {
		Name    string
		Present bool
		Bits    uint64
	}
	type KILVM07AvailabilityIdentity struct {
		Name                 string
		EventAt, AvailableAt time.Time
		Present              bool
	}
	type KILVM07AvailabilityEnvelope struct {
		DecisionAt time.Time
		Features   []KILVM07AvailabilityIdentity
	}
	vals := make([]KILVM07FeatureIdentity, len(f.Features))
	avail := make([]KILVM07AvailabilityIdentity, len(f.Features))
	for i, x := range f.Features {
		vals[i] = KILVM07FeatureIdentity{x.Name, x.Present, x.Bits}
		avail[i] = KILVM07AvailabilityIdentity{x.Name, x.EventAt, x.AvailableAt, x.Present}
	}
	p, pOK := kilVM07Hash("KILVM07/formula/v1", f.Steps)
	v, vOK := kilVM07Hash("KILVM07/features/v1", vals)
	a, aOK := kilVM07Hash("KILVM07/availability/v1", KILVM07AvailabilityEnvelope{f.DecisionAt, avail})
	if !pOK || !vOK || !aOK {
		return KILVM07Identity{}, kilVM07Hold("FROZEN", 0, "identity encoding failure")
	}
	return KILVM07Identity{p, v, a}, KILVM07Report{Status: "PASS"}
}

func kilVM07UnknownValue(reason string) KILVM07Value {
	return KILVM07Value{Status: KILVM07Unknown, Reason: reason}
}

// kilVM07Expected checks each bounded fixture operation independently of
// any caller-provided trace. This is a restricted arithmetic audit oracle,
// not a runtime or an importer of executable proposals.
func kilVM07Expected(f KILVM07Frozen, s KILVM07Step, prior []KILVM07Value) KILVM07Value {
	switch s.Op {
	case "LITERAL":
		return KILVM07Value{Status: KILVM07Known, Bits: s.LiteralBits}
	case "FEATURE":
		x := f.Features[s.Feature-1]
		if !x.Present {
			if !x.AvailableAt.IsZero() && x.AvailableAt.After(f.DecisionAt) {
				return kilVM07UnknownValue("LATE")
			}
			return kilVM07UnknownValue("MISSING")
		}
		return KILVM07Value{Status: KILVM07Known, Bits: x.Bits}
	}
	a := prior[s.Operands[0]]
	if a.Status != KILVM07Known {
		return a
	}
	x := math.Float64frombits(a.Bits)
	var z float64
	if kilVM07Arity(s.Op) == 1 {
		switch s.Op {
		case "NEG":
			z = -x
		case "ABS":
			z = math.Abs(x)
		}
	} else {
		b := prior[s.Operands[1]]
		if b.Status != KILVM07Known {
			return b
		}
		y := math.Float64frombits(b.Bits)
		switch s.Op {
		case "ADD":
			z = x + y
		case "SUB":
			z = x - y
		case "MUL":
			z = x * y
		case "DIV":
			if y == 0 {
				return kilVM07UnknownValue("ZERO_DIVIDE")
			}
			z = x / y
		}
	}
	bits := math.Float64bits(z)
	if !kilVM07Finite(bits) {
		return kilVM07UnknownValue("NONFINITE")
	}
	return KILVM07Value{Status: KILVM07Known, Bits: bits}
}

// kilVM07RegisterNext implements only the frozen register-binding rule for
// the fixture. Both ordered reads must resolve against the old snapshot.
// A shared operand is one distinct source, not both slots.
func kilVM07RegisterNext(old [2]int, step KILVM07Step) ([2]int, bool) {
	arity := kilVM07Arity(step.Op)
	used := [2]bool{}
	for j := 0; j < arity; j++ {
		found := false
		for slot, def := range old {
			if def != 0 && def == step.Operands[j] {
				used[slot] = true
				found = true
				break
			}
		}
		if !found {
			return [2]int{}, false
		}
	}
	switch {
	case used[0] && used[1]:
		return [2]int{step.ID, 0}, true
	case used[0]:
		old[0] = step.ID
	case used[1]:
		old[1] = step.ID
	case old[0] == 0:
		old[0] = step.ID
	case old[1] == 0:
		old[1] = step.ID
	default:
		return [2]int{}, false
	}
	return old, true
}

// KILVM07Audit requires exactly one independently supplied execution trace
// per view, in the named order. Each is checked against the same immutable
// identity and ordered arithmetic oracle. Exact equality is on bits, status
// and reason; no tolerance path is configured for this restricted fixture.
// (Native AST/RPN parsing, execution authenticity and the independent
// normalization mapping are caller/integration obligations.)
// Invalid input never yields a partial PASS. No aggregate score masks a mismatch.
func KILVM07Audit(f KILVM07Frozen, runs []KILVM07Run) KILVM07Report {
	ident, r := KILVM07Identities(f)
	if r.Status != "PASS" {
		return r
	}
	views := [3]string{KILVM07RegisterView, KILVM07ASTView, KILVM07RPNView}
	if len(runs) != len(views) {
		return kilVM07Hold("RUNS", 0, "expected exactly three runs")
	}
	prior := make([]KILVM07Value, len(f.Steps)+1)
	for _, s := range f.Steps {
		prior[s.ID] = kilVM07Expected(f, s, prior)
	}
	for i, run := range runs {
		view := views[i]
		if run.View != view || run.ProgramHash != ident.ProgramHash || run.FeatureHash != ident.FeatureHash || run.AvailabilityHash != ident.AvailabilityHash {
			return kilVM07Hold(view, 0, "view or frozen identity mismatch")
		}
		if len(run.Trace) != len(f.Steps) {
			return kilVM07Hold(view, 0, "trace dimension mismatch")
		}
		regs := [2]int{}
		for j, s := range f.Steps {
			entry := run.Trace[j]
			if entry.Step != s {
				return kilVM07Hold(view, s.ID, "ordered definition mismatch")
			}
			if entry.Value != prior[s.ID] {
				return kilVM07Hold(view, s.ID, "output bits, knownness or error mismatch")
			}
			if view == KILVM07RegisterView {
				next, ok := kilVM07RegisterNext(regs, s)
				if !ok || entry.Before != regs || entry.After != next {
					return kilVM07Hold(view, s.ID, "register binding mismatch")
				}
				regs = next
			} else if entry.Before != ([2]int{}) || entry.After != ([2]int{}) {
				return kilVM07Hold(view, s.ID, "unexpected register metadata")
			}
		}
		last := len(f.Steps)
		if view == KILVM07RegisterView && regs != ([2]int{last, 0}) {
			return kilVM07Hold(view, last, "terminal must be exclusive Reg0")
		}
		if run.FinalID != last || run.Final != prior[last] {
			return kilVM07Hold(view, last, "terminal output mismatch")
		}
	}
	return KILVM07Report{Status: "PASS"}
}

// KILVM07Fixture retains the old source-facing fields solely to keep former
// callers compiling. Opaque legacy fields lack validation provenance; only
// a fully typed frozen fixture plus all three runs can PASS.
type KILVM07Fixture struct {
	Reg0   int
	Reg1   int
	Expr   string
	AST    any
	DAG    any
	RPN    []string
	Result any
	Frozen KILVM07Frozen
	Runs   []KILVM07Run
}

// NewKILVM07Fixture is the legacy constructor. Its empty result fails closed.
func NewKILVM07Fixture() *KILVM07Fixture { return &KILVM07Fixture{} }

// ValidateRuns is the legacy bool entry point, now fail-closed for arbitrary
// opaque legacy evidence and nil receivers.
func (f *KILVM07Fixture) ValidateRuns() bool {
	return f != nil && f.Reg0 == 0 && f.Reg1 == 0 && f.Expr == "" &&
		f.AST == nil && f.DAG == nil && f.RPN == nil && f.Result == nil &&
		KILVM07Audit(f.Frozen, f.Runs).Status == "PASS"
}
