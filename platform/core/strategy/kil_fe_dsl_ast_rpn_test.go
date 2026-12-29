package strategy

import (
	"math"
	"reflect"
	"testing"
)

func KILFEDSL02TestCodec(t *testing.T, limits KILFEDSL02Limits) *KILFEDSL02Codec {
	t.Helper()
	c, err := KILFEDSL02NewCodec(map[string]int{"Add": 2, "Sub": 2, "Sum": 2, "Abs": 1}, limits)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func KILFEDSL02TestDefaultLimits() KILFEDSL02Limits {
	return KILFEDSL02Limits{MaxDepth: 20, MaxNodes: 100, MaxTokens: 102}
}

func KILFEDSL02TestTerminal(v interface{}) *KILFEDSLNodeV0 {
	return &KILFEDSLNodeV0{Value: v}
}

func KILFEDSL02TestUnary(child *KILFEDSLNodeV0) *KILFEDSLNodeV0 {
	return &KILFEDSLNodeV0{Op: "Abs", Children: []*KILFEDSLNodeV0{child}}
}

func KILFEDSL02TestFramed(interior ...KILFEDSLTokenV0) []KILFEDSLTokenV0 {
	ts := []KILFEDSLTokenV0{{Op: KILFEDSL02Begin}}
	ts = append(ts, interior...)
	return append(ts, KILFEDSLTokenV0{Op: KILFEDSL02End})
}

func TestKILFEDSL02CanonicalNestedReference(t *testing.T) {
	c := KILFEDSL02TestCodec(t, KILFEDSL02TestDefaultLimits())
	price := KILFEDSL02Feature{ID: "close", Unit: KILFEDSL02Price}
	correction := KILFEDSL02Quantity{Value: 1.25, Unit: KILFEDSL02Price}
	window := KILFEDSL02Window{Count: 5, Unit: KILFEDSL02Minutes}
	root := &KILFEDSLNodeV0{Op: "Sub", Children: []*KILFEDSLNodeV0{
		{Op: "Sum", Children: []*KILFEDSLNodeV0{
			{Op: "Add", Children: []*KILFEDSLNodeV0{
				KILFEDSL02TestTerminal(price),
				KILFEDSL02TestTerminal(correction),
			}},
			KILFEDSL02TestTerminal(window),
		}},
		KILFEDSL02TestTerminal(KILFEDSL02Quantity{Value: 2, Unit: KILFEDSL02Price}),
	}}
	// Independent hand-enumerated expected postorder; not derived from
	// either converter. The trailing Sub operand order is intentional.
	want := []KILFEDSLTokenV0{
		{Op: "BEGIN"}, {Value: price}, {Value: correction}, {Op: "Add"},
		{Value: window}, {Op: "Sum"},
		{Value: KILFEDSL02Quantity{Value: 2, Unit: KILFEDSL02Price}},
		{Op: "Sub"}, {Op: "END"},
	}
	got, err := c.KILFEDSL02ASTToRPN(root)
	if err != nil || !reflect.DeepEqual(want, got) {
		t.Fatalf("postorder mismatch: %v, %v", got, err)
	}
	rebuilt, err := c.KILFEDSL02RPNToAST(want)
	if err != nil || !c.KILFEDSL02EqualAST(root, rebuilt) {
		t.Fatalf("AST roundtrip failed: %v", err)
	}
	if rebuilt.Op != "Sub" || len(rebuilt.Children) != 2 ||
		rebuilt.Children[0].Op != "Sum" ||
		rebuilt.Children[0].Children[1].Value != window ||
		rebuilt.Children[1].Value != (KILFEDSL02Quantity{Value: 2, Unit: KILFEDSL02Price}) {
		t.Fatal("reconstructed tree has wrong ordered children or typed window")
	}
	again, err := c.KILFEDSL02ASTToRPN(rebuilt)
	if err != nil || !reflect.DeepEqual(again, want) {
		t.Fatal("canonical RPN roundtrip changed tokens")
	}
	// Do not accept swapped noncommutative operands as equal structure.
	rebuilt.Children[0], rebuilt.Children[1] = rebuilt.Children[1], rebuilt.Children[0]
	if c.KILFEDSL02EqualAST(root, rebuilt) {
		t.Fatal("Sub operands were treated as commutative")
	}
}

func TestKILFEDSL02FrozenArity(t *testing.T) {
	arity := map[string]int{"Sub": 2}
	c, err := KILFEDSL02NewCodec(arity, KILFEDSL02TestDefaultLimits())
	if err != nil {
		t.Fatal(err)
	}
	// Mutating the caller's map after construction must not change codec.
	delete(arity, "Sub")
	arity["Other"] = 1
	a := &KILFEDSLNodeV0{Op: "Sub", Children: []*KILFEDSLNodeV0{
		KILFEDSL02TestTerminal(3), KILFEDSL02TestTerminal(1),
	}}
	if _, err := c.KILFEDSL02ASTToRPN(a); err != nil {
		t.Fatal("caller mutation changed frozen arity", err)
	}
	other := &KILFEDSLNodeV0{Op: "Other", Children: []*KILFEDSLNodeV0{KILFEDSL02TestTerminal(1)}}
	if got, err := c.KILFEDSL02ASTToRPN(other); err == nil || got != nil {
		t.Fatal("post-construction opcode injection accepted")
	}
	tables := []map[string]int{
		nil,
		{"BEGIN": 1},
		{"END": 1},
		{"": 1},
		{"bad op": 1},
		{"Add": 0},
		{"Add": -1},
		{"Add": MaxTokensV0},
	}
	for _, table := range tables {
		if got, err := KILFEDSL02NewCodec(table, KILFEDSL02TestDefaultLimits()); err == nil || got != nil {
			t.Fatalf("accepted invalid arity table %v", table)
		}
	}
	limits := []KILFEDSL02Limits{
		{0, 10, 12}, {1, 0, 12}, {1, 1, 2}, {MaxDepthV0 + 1, 10, 12},
		{1, MaxTokensV0 + 1, 12}, {1, 1, MaxTokensV0 + 3},
	}
	for _, lim := range limits {
		if got, err := KILFEDSL02NewCodec(map[string]int{"Add": 2}, lim); err == nil || got != nil {
			t.Fatalf("accepted invalid limit %+v", lim)
		}
	}
	var zero KILFEDSL02Codec
	if got, err := zero.KILFEDSL02ASTToRPN(KILFEDSL02TestTerminal(1)); err == nil || got != nil {
		t.Fatal("zero codec accepted")
	}
}

func TestKILFEDSL02MalformedAST(t *testing.T) {
	c := KILFEDSL02TestCodec(t, KILFEDSL02TestDefaultLimits())
	leaf := KILFEDSL02TestTerminal(1)
	cycle := &KILFEDSLNodeV0{Op: "Abs"}
	cycle.Children = []*KILFEDSLNodeV0{cycle}
	invalid := []*KILFEDSLNodeV0{
		nil,
		{},
		{Value: []int{1}},
		{Value: map[string]int{"x": 1}},
		{Value: "close"},
		{Value: math.NaN()},
		{Value: math.Inf(1)},
		{Value: KILFEDSL02Quantity{Value: 1, Unit: KILFEDSL02Series}},
		{Value: KILFEDSL02Quantity{Value: math.Inf(-1), Unit: KILFEDSL02Volume}},
		{Value: KILFEDSL02Feature{ID: "a b", Unit: KILFEDSL02Price}},
		{Value: KILFEDSL02Feature{ID: "x", Unit: "unknown"}},
		{Value: KILFEDSL02Window{Count: -1, Unit: KILFEDSL02Bars}},
		{Value: KILFEDSL02Window{Count: 1, Unit: "future"}},
		{Value: KILFEDSL02Window{Count: 1<<63 - 1, Unit: KILFEDSL02Days}},
		{Value: 1, Children: []*KILFEDSLNodeV0{leaf}},
		{Op: "Unknown", Children: []*KILFEDSLNodeV0{leaf}},
		{Op: "BEGIN", Children: []*KILFEDSLNodeV0{leaf}},
		{Op: "Abs", Value: 1, Children: []*KILFEDSLNodeV0{leaf}},
		{Op: "Abs"},
		{Op: "Abs", Children: []*KILFEDSLNodeV0{nil}},
		{Op: "Add", Children: []*KILFEDSLNodeV0{leaf, leaf}}, // shared pointer
		cycle,
	}
	for i, item := range invalid {
		if got, err := c.KILFEDSL02ASTToRPN(item); err == nil || got != nil {
			t.Fatalf("AST case %d accepted or leaked partial result", i)
		}
		if c.KILFEDSL02EqualAST(item, item) {
			t.Fatalf("invalid AST case %d compared equal", i)
		}
	}
	// Equal-valued but distinct nodes are not shared references.
	if _, err := c.KILFEDSL02ASTToRPN(&KILFEDSLNodeV0{Op: "Add", Children: []*KILFEDSLNodeV0{
		KILFEDSL02TestTerminal(1), KILFEDSL02TestTerminal(1),
	}}); err != nil {
		t.Fatal("distinct equal-valued subtrees rejected", err)
	}
}

func TestKILFEDSL02MalformedRPN(t *testing.T) {
	c := KILFEDSL02TestCodec(t, KILFEDSL02TestDefaultLimits())
	cases := [][]KILFEDSLTokenV0{
		nil,
		{{Value: 1}},
		{{Op: "BEGIN"}, {Op: "END"}},
		{{Op: "BEGIN", Value: 1}, {Value: 1}, {Op: "END"}},
		{{Op: "BEGIN"}, {Value: 1}, {Op: "END", Value: 1}},
		{{Op: "END"}, {Value: 1}, {Op: "BEGIN"}},
		KILFEDSL02TestFramed(KILFEDSLTokenV0{Op: "END"}),
		KILFEDSL02TestFramed(KILFEDSLTokenV0{Op: "BEGIN"}),
		KILFEDSL02TestFramed(KILFEDSLTokenV0{Value: 1}, KILFEDSLTokenV0{Value: 2}),
		KILFEDSL02TestFramed(KILFEDSLTokenV0{Value: 1}, KILFEDSLTokenV0{Op: "Sub"}),
		KILFEDSL02TestFramed(KILFEDSLTokenV0{Value: 1}, KILFEDSLTokenV0{Op: "Other"}),
		KILFEDSL02TestFramed(KILFEDSLTokenV0{Value: 1}, KILFEDSLTokenV0{Op: "Abs", Value: 1}),
		KILFEDSL02TestFramed(KILFEDSLTokenV0{}),
		KILFEDSL02TestFramed(KILFEDSLTokenV0{Value: []int{1}}),
		KILFEDSL02TestFramed(KILFEDSLTokenV0{Value: math.NaN()}),
		KILFEDSL02TestFramed(KILFEDSLTokenV0{Value: math.Inf(-1)}),
		KILFEDSL02TestFramed(KILFEDSLTokenV0{Value: KILFEDSL02Window{Count: 0, Unit: KILFEDSL02Bars}}),
	}
	for i, tokens := range cases {
		if got, err := c.KILFEDSL02RPNToAST(tokens); err == nil || got != nil {
			t.Fatalf("RPN case %d accepted or leaked partial tree", i)
		}
	}
}

func TestKILFEDSL02BoundariesBothDirections(t *testing.T) {
	const n = 4
	root := KILFEDSL02TestTerminal(1)
	interior := []KILFEDSLTokenV0{{Value: 1}}
	for i := 1; i < n; i++ {
		root = KILFEDSL02TestUnary(root)
		interior = append(interior, KILFEDSLTokenV0{Op: "Abs"})
	}
	framed := KILFEDSL02TestFramed(interior...)
	c := KILFEDSL02TestCodec(t, KILFEDSL02Limits{n, n, n + 2})
	if got, err := c.KILFEDSL02ASTToRPN(root); err != nil || !reflect.DeepEqual(got, framed) {
		t.Fatal("boundary AST rejected", err)
	}
	if got, err := c.KILFEDSL02RPNToAST(framed); err != nil || !c.KILFEDSL02EqualAST(root, got) {
		t.Fatal("boundary RPN rejected", err)
	}
	for _, limits := range []KILFEDSL02Limits{{n - 1, n, n + 2}, {n, n - 1, n + 2}, {n, n, n + 1}} {
		bounded := KILFEDSL02TestCodec(t, limits)
		if got, err := bounded.KILFEDSL02ASTToRPN(root); err == nil || got != nil {
			t.Fatalf("AST exceeded independent limit %+v", limits)
		}
		if got, err := bounded.KILFEDSL02RPNToAST(framed); err == nil || got != nil {
			t.Fatalf("RPN exceeded independent limit %+v", limits)
		}
	}
	wideCodec, err := KILFEDSL02NewCodec(map[string]int{"Wide": 8}, KILFEDSL02Limits{2, 8, 10})
	if err != nil {
		t.Fatal(err)
	}
	wide := &KILFEDSLNodeV0{Op: "Wide"}
	for i := 0; i < 8; i++ {
		wide.Children = append(wide.Children, KILFEDSL02TestTerminal(i))
	}
	if got, err := wideCodec.KILFEDSL02ASTToRPN(wide); err == nil || got != nil {
		t.Fatal("wide valid-arity tree escaped node budget")
	}
}

func TestKILFEDSL02TypedIdentityAndCopies(t *testing.T) {
	c := KILFEDSL02TestCodec(t, KILFEDSL02TestDefaultLimits())
	minusZero := math.Copysign(0, -1)
	values := []interface{}{
		int(3), int64(3), float64(3), true,
		minusZero,
		KILFEDSL02Quantity{Value: minusZero, Unit: KILFEDSL02Dimensionless},
		KILFEDSL02Window{Count: 60, Unit: KILFEDSL02Seconds},
		KILFEDSL02Window{Count: 1, Unit: KILFEDSL02Minutes},
		KILFEDSL02Feature{ID: "close", Unit: KILFEDSL02Price},
	}
	for i, val := range values {
		a := KILFEDSL02TestTerminal(val)
		rpn, err := c.KILFEDSL02ASTToRPN(a)
		if err != nil {
			t.Fatal(err)
		}
		b, err := c.KILFEDSL02RPNToAST(rpn)
		if err != nil || !KILFEDSL02EqualValue(val, b.Value) {
			t.Fatalf("typed terminal %d changed during roundtrip: %v", i, err)
		}
	}
	distinct := [][2]interface{}{
		{int(3), int64(3)}, {int(3), float64(3)}, {float64(0), minusZero},
		{KILFEDSL02Quantity{Value: 3, Unit: KILFEDSL02Price}, KILFEDSL02Quantity{Value: 3, Unit: KILFEDSL02Volume}},
		{values[6], values[7]},
	}
	for _, pair := range distinct {
		if c.KILFEDSL02EqualAST(KILFEDSL02TestTerminal(pair[0]), KILFEDSL02TestTerminal(pair[1])) {
			t.Fatal("distinct typed terminal identities aliased", pair)
		}
	}
	root := &KILFEDSLNodeV0{Op: "Sub", Children: []*KILFEDSLNodeV0{
		KILFEDSL02TestTerminal(3), KILFEDSL02TestTerminal(2),
	}}
	tokens, err := c.KILFEDSL02ASTToRPN(root)
	if err != nil {
		t.Fatal(err)
	}
	rebuilt, err := c.KILFEDSL02RPNToAST(tokens)
	if err != nil {
		t.Fatal(err)
	}
	rebuilt.Children[0].Value = 100
	if root.Children[0].Value != 3 || tokens[1].Value != 3 {
		t.Fatal("returned AST mutated original tree/token stream")
	}
	tokens[1].Value = 200
	if root.Children[0].Value != 3 || rebuilt.Children[0].Value != 100 {
		t.Fatal("returned tokens alias original or reconstructed AST")
	}
}

func TestKILFEDSL02LegacyWrappers(t *testing.T) {
	root := &KILFEDSLNodeV0{Op: "Sub", Children: []*KILFEDSLNodeV0{
		{Op: "Add", Children: []*KILFEDSLNodeV0{
			KILFEDSL02TestTerminal(1), KILFEDSL02TestTerminal(2),
		}},
		KILFEDSL02TestTerminal(3),
	}}
	want := []KILFEDSLTokenV0{{Value: 1}, {Value: 2}, {Op: "Add"}, {Value: 3}, {Op: "Sub"}}
	got, err := astToRPNV0(root)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal("legacy unframed RPN changed", err)
	}
	rebuilt, err := rpnToASTV0(want)
	if err != nil || !equalASTV0(root, rebuilt) {
		t.Fatal("legacy roundtrip failed", err)
	}
	if out, err := rpnToASTV0([]KILFEDSLTokenV0{{Op: "Mul"}}); err == nil || out != nil {
		t.Fatal("legacy opcode must be known")
	}
	if out, err := rpnToASTV0(KILFEDSL02TestFramed(KILFEDSLTokenV0{Value: 1})); err == nil || out != nil {
		t.Fatal("legacy helper accepted embedded markers")
	}
}
