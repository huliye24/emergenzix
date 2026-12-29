package strategy

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func kilVM07TestKnown(n float64) KILVM07Value {
	return KILVM07Value{Status: KILVM07Known, Bits: math.Float64bits(n)}
}

func kilVM07TestUnknown(r string) KILVM07Value {
	return KILVM07Value{Status: KILVM07Unknown, Reason: r}
}

// Independent hand-computed trace fixture. No arithmetic or register oracle
// from the implementation is reused to generate expected step results.
func kilVM07TestRuns(t *testing.T, f KILVM07Frozen, vals []KILVM07Value, bindings [][2]int) []KILVM07Run {
	t.Helper()
	ident, report := KILVM07Identities(f)
	if report.Status != "PASS" {
		t.Fatalf("invalid test fixture: %+v", report)
	}
	if len(vals) != len(f.Steps) || len(bindings) != len(f.Steps) {
		t.Fatal("test fixture dimensions differ")
	}
	runs := make([]KILVM07Run, 0, 3)
	for _, v := range []string{KILVM07RegisterView, KILVM07ASTView, KILVM07RPNView} {
		trace := make([]KILVM07TraceStep, len(vals))
		for i := range vals {
			trace[i] = KILVM07TraceStep{Step: f.Steps[i], Value: vals[i]}
			if v == KILVM07RegisterView {
				if i != 0 {
					trace[i].Before = bindings[i-1]
				}
				trace[i].After = bindings[i]
			}
		}
		runs = append(runs, KILVM07Run{
			View: v, ProgramHash: ident.ProgramHash, FeatureHash: ident.FeatureHash,
			AvailabilityHash: ident.AvailabilityHash, Trace: trace, FinalID: len(vals), Final: vals[len(vals)-1],
		})
	}
	return runs
}

func kilVM07TestCutoff() time.Time {
	return time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
}

func kilVM07TestOHLC(t *testing.T, low float64) (KILVM07Frozen, []KILVM07Run) {
	t.Helper()
	cut := kilVM07TestCutoff()
	high := 12.0
	// Restricted two-register formula: 6/(high-low), yielding 1.5 or UNKNOWN.
	f := KILVM07Frozen{
		DecisionAt: cut,
		Features: []KILVM07Feature{
			{Name: "HIGH", EventAt: cut.Add(-time.Minute), AvailableAt: cut, Present: true, Bits: math.Float64bits(high)},
			{Name: "LOW", EventAt: cut.Add(-time.Minute), AvailableAt: cut, Present: true, Bits: math.Float64bits(low)},
		},
		Steps: []KILVM07Step{
			{ID: 1, Op: "FEATURE", Feature: 1}, {ID: 2, Op: "FEATURE", Feature: 2},
			{ID: 3, Op: "SUB", Operands: [2]int{1, 2}},
			{ID: 4, Op: "LITERAL", LiteralBits: math.Float64bits(6)},
			{ID: 5, Op: "DIV", Operands: [2]int{4, 3}},
		},
	}
	final := kilVM07TestKnown(1.5)
	if low == 12 {
		final = kilVM07TestUnknown("ZERO_DIVIDE")
	}
	vals := []KILVM07Value{kilVM07TestKnown(high), kilVM07TestKnown(low), kilVM07TestKnown(high - low), kilVM07TestKnown(6), final}
	bindings := [][2]int{{1, 0}, {1, 2}, {3, 0}, {3, 4}, {5, 0}}
	return f, kilVM07TestRuns(t, f, vals, bindings)
}

func TestKILVM07OHLCExactAndZeroRange(t *testing.T) {
	for _, low := range []float64{8, 12} {
		f, runs := kilVM07TestOHLC(t, low)
		if r := KILVM07Audit(f, runs); r.Status != "PASS" {
			t.Fatalf("expected conformance: %+v", r)
		}
		legacy := NewKILVM07Fixture()
		if legacy.ValidateRuns() {
			t.Fatal("empty placeholder accepted")
		}
		legacy.Frozen = f
		legacy.Runs = runs
		if !legacy.ValidateRuns() {
			t.Fatal("typed fixture rejected at legacy entrypoint")
		}
		legacy.Expr = "opaque"
		if legacy.ValidateRuns() {
			t.Fatal("opaque legacy witness accepted")
		}
	}
}

func TestKILVM07MissingAndLate(t *testing.T) {
	cut := kilVM07TestCutoff()
	for _, late := range []bool{false, true} {
		x := KILVM07Feature{Name: "PRICE"}
		reason := "MISSING"
		if late {
			x.EventAt = cut.Add(-time.Minute)
			x.AvailableAt = cut.Add(time.Second)
			reason = "LATE"
		}
		f := KILVM07Frozen{DecisionAt: cut, Features: []KILVM07Feature{x}, Steps: []KILVM07Step{
			{ID: 1, Op: "FEATURE", Feature: 1}, {ID: 2, Op: "NEG", Operands: [2]int{1, 0}},
		}}
		v := kilVM07TestUnknown(reason)
		runs := kilVM07TestRuns(t, f, []KILVM07Value{v, v}, [][2]int{{1, 0}, {2, 0}})
		if r := KILVM07Audit(f, runs); r.Status != "PASS" {
			t.Fatalf("late=%v: %+v", late, r)
		}
		runs[2].Trace[0].Value = kilVM07TestKnown(0)
		if r := KILVM07Audit(f, runs); r.Status != "HOLD" || r.View != KILVM07RPNView || r.Step != 1 {
			t.Fatalf("one mask mismatch: %+v", r)
		}
		f.Features[0].Present = true
		f.Features[0].Bits = math.Float64bits(1)
		if r := KILVM07Audit(f, runs); r.Status != "HOLD" || r.View != "FROZEN" {
			t.Fatalf("future/missing value admitted: %+v", r)
		}
	}
}

func TestKILVM07UnaryAliasAndSignedZero(t *testing.T) {
	nz := math.Copysign(0, -1)
	f := KILVM07Frozen{DecisionAt: kilVM07TestCutoff(), Steps: []KILVM07Step{
		{ID: 1, Op: "LITERAL", LiteralBits: math.Float64bits(nz)},
		{ID: 2, Op: "NEG", Operands: [2]int{1, 0}},
		{ID: 3, Op: "ADD", Operands: [2]int{2, 2}},
	}}
	runs := kilVM07TestRuns(t, f, []KILVM07Value{kilVM07TestKnown(nz), kilVM07TestKnown(0), kilVM07TestKnown(0)}, [][2]int{{1, 0}, {2, 0}, {3, 0}})
	if r := KILVM07Audit(f, runs); r.Status != "PASS" {
		t.Fatalf("unary and repeated alias: %+v", r)
	}
	runs[1].Trace[0].Value = kilVM07TestKnown(0)
	if r := KILVM07Audit(f, runs); r.Status != "HOLD" || r.View != KILVM07ASTView || r.Step != 1 {
		t.Fatalf("signed zero mismatch: %+v", r)
	}
}

func TestKILVM07AdversarialOrderedAndTerminal(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*KILVM07Frozen, []KILVM07Run)
		view   string
		step   int
	}{
		{"swapped noncommutative operands", func(_ *KILVM07Frozen, r []KILVM07Run) { r[2].Trace[4].Step.Operands = [2]int{3, 4} }, KILVM07RPNView, 5},
		{"matched but wrong arithmetic", func(_ *KILVM07Frozen, r []KILVM07Run) {
			for i := range r {
				r[i].Trace[4].Value = kilVM07TestKnown(4.0 / 6)
				r[i].Final = r[i].Trace[4].Value
			}
		}, KILVM07RegisterView, 5},
		{"terminal reg1", func(_ *KILVM07Frozen, r []KILVM07Run) { r[0].Trace[4].After = [2]int{0, 5} }, KILVM07RegisterView, 5},
		{"stale read", func(_ *KILVM07Frozen, r []KILVM07Run) { r[0].Trace[4].Before = [2]int{1, 4} }, KILVM07RegisterView, 5},
		{"one final wrong", func(_ *KILVM07Frozen, r []KILVM07Run) { r[1].Final = kilVM07TestUnknown("MISSING") }, KILVM07ASTView, 5},
		{"feature hash", func(_ *KILVM07Frozen, r []KILVM07Run) { r[1].FeatureHash = "" }, KILVM07ASTView, 0},
		{"availability hash", func(_ *KILVM07Frozen, r []KILVM07Run) { r[2].AvailabilityHash = "" }, KILVM07RPNView, 0},
		{"wrong actual timing", func(f *KILVM07Frozen, _ []KILVM07Run) { f.Features[0].AvailableAt = f.DecisionAt.Add(-time.Second) }, KILVM07RegisterView, 0},
		{"unsupported opcode", func(f *KILVM07Frozen, _ []KILVM07Run) { f.Steps[4].Op = "unsupported" }, "FROZEN", 5},
		{"wrong source time", func(f *KILVM07Frozen, _ []KILVM07Run) {
			f.Features[0].AvailableAt = f.Features[0].EventAt.Add(-time.Second)
		}, "FROZEN", 0},
		{"nonfinite input", func(f *KILVM07Frozen, _ []KILVM07Run) { f.Features[0].Bits = math.Float64bits(math.Inf(1)) }, "FROZEN", 0},
		{"invalid UTC", func(f *KILVM07Frozen, _ []KILVM07Run) { f.DecisionAt = f.DecisionAt.In(time.FixedZone("local", 0)) }, "FROZEN", 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f, runs := kilVM07TestOHLC(t, 8)
			tc.mutate(&f, runs)
			r := KILVM07Audit(f, runs)
			if r.Status != "HOLD" || r.View != tc.view || r.Step != tc.step {
				t.Fatalf("wrong first mismatch: %+v", r)
			}
		})
	}
}

func TestKILVM07BoundsAndOverflow(t *testing.T) {
	f := KILVM07Frozen{DecisionAt: kilVM07TestCutoff(), Steps: []KILVM07Step{
		{ID: 1, Op: "LITERAL", LiteralBits: math.Float64bits(math.MaxFloat64)},
		{ID: 2, Op: "MUL", Operands: [2]int{1, 1}},
	}}
	vals := []KILVM07Value{kilVM07TestKnown(math.MaxFloat64), kilVM07TestUnknown("NONFINITE")}
	runs := kilVM07TestRuns(t, f, vals, [][2]int{{1, 0}, {2, 0}})
	if r := KILVM07Audit(f, runs); r.Status != "PASS" {
		t.Fatalf("finite inputs overflow: %+v", r)
	}
	f.Steps = make([]KILVM07Step, KILVM07MaxSteps+1)
	if r := KILVM07Audit(f, runs); r.Status != "HOLD" {
		t.Fatal("excessive dimensions accepted")
	}
	if r := KILVM07Audit(KILVM07Frozen{}, nil); r.Status != "HOLD" {
		t.Fatal("empty fixture accepted")
	}
}

func TestKILVM07DeterminismAndImmutable(t *testing.T) {
	f, runs := kilVM07TestOHLC(t, 8)
	fBefore := f
	fBefore.Features = append([]KILVM07Feature(nil), f.Features...)
	fBefore.Steps = append([]KILVM07Step(nil), f.Steps...)
	rBefore := append([]KILVM07Run(nil), runs...)
	for i := range rBefore {
		rBefore[i].Trace = append([]KILVM07TraceStep(nil), runs[i].Trace...)
	}
	a, b := KILVM07Audit(f, runs), KILVM07Audit(f, runs)
	if a.Status != "PASS" || a != b || !reflect.DeepEqual(f, fBefore) || !reflect.DeepEqual(runs, rBefore) {
		t.Fatal("nondeterministic or mutable audit")
	}
}

// This test drives the valid strict-two-register OHLC-derived formula
// (high-low)/close. It avoids inventing an extra slot merely to hold
// both differences in (close-open)/(high-low). The separate zero-divide
// fixture exercises an unavailable zero-range ratio.
func TestKILVM07OHLCIndependentNormalization(t *testing.T) {
	type kilVM07RawNode struct {
		Op          string
		Feature     int
		Left, Right *kilVM07RawNode
	}
	type kilVM07RawToken struct {
		Op      string
		Feature int
	}
	type kilVM07NativeValue struct {
		ID    int
		Value float64
	}
	cut := kilVM07TestCutoff()
	for _, tc := range []struct {
		name                         string
		open, high, low, close, want float64
	}{
		{"ordinary", 9, 13, 7, 11, 6.0 / 11.0},
		{"zero range", 10, 10, 10, 10, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := KILVM07Frozen{DecisionAt: cut, Steps: []KILVM07Step{
				{ID: 1, Op: "FEATURE", Feature: 1},
				{ID: 2, Op: "FEATURE", Feature: 2},
				{ID: 3, Op: "SUB", Operands: [2]int{1, 2}},
				{ID: 4, Op: "FEATURE", Feature: 3},
				{ID: 5, Op: "DIV", Operands: [2]int{3, 4}},
			}}
			for i, value := range []float64{tc.high, tc.low, tc.close, tc.open} {
				f.Features = append(f.Features, KILVM07Feature{Name: []string{"HIGH", "LOW", "CLOSE", "OPEN"}[i], EventAt: cut.Add(-time.Minute), AvailableAt: cut, Present: true, Bits: math.Float64bits(value)})
			}
			// Register witness is declared independently by hand; the
			// AST and RPN witnesses below are derived from separate raw
			// views, not copies of the frozen steps.
			runs := kilVM07TestRuns(t, f, []KILVM07Value{
				kilVM07TestKnown(tc.high), kilVM07TestKnown(tc.low), kilVM07TestKnown(tc.high - tc.low), kilVM07TestKnown(tc.close), kilVM07TestKnown(tc.want),
			}, [][2]int{{1, 0}, {1, 2}, {3, 0}, {3, 4}, {5, 0}})
			arithmetic := func(op string, a, b float64) float64 {
				switch op {
				case "SUB":
					return a - b
				case "DIV":
					return a / b
				default:
					t.Fatalf("invalid independent witness op: %s", op)
					return 0
				}
			}
			// AST postorder normalization assigns a semantic definition
			// ID after independently visiting ordered child nodes.
			tree := &kilVM07RawNode{Op: "DIV", Left: &kilVM07RawNode{Op: "SUB", Left: &kilVM07RawNode{Op: "FEATURE", Feature: 1}, Right: &kilVM07RawNode{Op: "FEATURE", Feature: 2}}, Right: &kilVM07RawNode{Op: "FEATURE", Feature: 3}}
			var ast []KILVM07TraceStep
			var walk func(*kilVM07RawNode) kilVM07NativeValue
			walk = func(node *kilVM07RawNode) kilVM07NativeValue {
				step := KILVM07Step{Op: node.Op, Feature: node.Feature}
				var v float64
				if node.Op == "FEATURE" {
					v = math.Float64frombits(f.Features[node.Feature-1].Bits)
				} else {
					a, b := walk(node.Left), walk(node.Right)
					step.Operands = [2]int{a.ID, b.ID}
					v = arithmetic(node.Op, a.Value, b.Value)
				}
				step.ID = len(ast) + 1
				ast = append(ast, KILVM07TraceStep{Step: step, Value: kilVM07TestKnown(v)})
				return kilVM07NativeValue{ID: step.ID, Value: v}
			}
			astResult := walk(tree)
			runs[1].Trace = ast
			runs[1].FinalID = astResult.ID
			runs[1].Final = kilVM07TestKnown(astResult.Value)
			// RPN normalization is built from a native token stack;
			// pop right then left, preserving noncommutative ordering.
			tokens := []kilVM07RawToken{{"FEATURE", 1}, {"FEATURE", 2}, {"SUB", 0}, {"FEATURE", 3}, {"DIV", 0}}
			var rpn []KILVM07TraceStep
			var stack []kilVM07NativeValue
			for _, token := range tokens {
				step := KILVM07Step{ID: len(rpn) + 1, Op: token.Op, Feature: token.Feature}
				var v float64
				if token.Op == "FEATURE" {
					v = math.Float64frombits(f.Features[token.Feature-1].Bits)
				} else {
					n := len(stack)
					if n < 2 {
						t.Fatal("independent RPN witness underflow")
					}
					a, b := stack[n-2], stack[n-1]
					stack = stack[:n-2]
					step.Operands = [2]int{a.ID, b.ID}
					v = arithmetic(token.Op, a.Value, b.Value)
				}
				stack = append(stack, kilVM07NativeValue{ID: step.ID, Value: v})
				rpn = append(rpn, KILVM07TraceStep{Step: step, Value: kilVM07TestKnown(v)})
			}
			if len(stack) != 1 {
				t.Fatal("bad independent RPN terminal")
			}
			runs[2].Trace = rpn
			runs[2].FinalID = stack[0].ID
			runs[2].Final = kilVM07TestKnown(stack[0].Value)
			if runs[1].Final != kilVM07TestKnown(tc.want) || runs[2].Final != kilVM07TestKnown(tc.want) {
				t.Fatal("independent arithmetic differs from fixed reference")
			}
			if got := KILVM07Audit(f, runs); got.Status != "PASS" {
				t.Fatalf("independent witnesses: %+v", got)
			}
			// Simulate normalization preserving a different native
			// subtraction order; no algebraic rewrites may mask it.
			runs[2].Trace[2].Step.Operands = [2]int{2, 1}
			if got := KILVM07Audit(f, runs); got.Status != "HOLD" || got.View != KILVM07RPNView || got.Step != 3 {
				t.Fatalf("ordered native witness mismatch not localized: %+v", got)
			}
		})
	}
}
