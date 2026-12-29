package strategy

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

func KILFEDSLVMV0FixtureConfig() KILFEDSLVMV0Config {
	return KILFEDSLVMV0Config{MaxSteps: 16, MaxStack: 8, MaxVector: 8, Decision: 10}
}

func KILFEDSLVMV0FixtureProgram(items ...KILFEDSLVMV0Instruction) []KILFEDSLVMV0Instruction {
	p := []KILFEDSLVMV0Instruction{{Op: "start"}}
	p = append(p, items...)
	return append(p, KILFEDSLVMV0Instruction{Op: "end"})
}

func KILFEDSLVMV0FixtureNumber(x float64, u KILFEDSLVMV0Unit) KILFEDSLVMV0Value {
	return KILFEDSLVMV0Value{Kind: KILFEDSLVMV0Numeric, Unit: u, Known: true, Number: x}
}

func KILFEDSLVMV0FixtureLiteral(x float64, u KILFEDSLVMV0Unit) KILFEDSLVMV0Instruction {
	return KILFEDSLVMV0Instruction{Op: "literal", Value: KILFEDSLVMV0FixtureNumber(x, u)}
}

func TestKILFEDSLVMV0ArithmeticReference(t *testing.T) {
	u := KILFEDSLVMV0Unit{Price: 1}
	c := KILFEDSLVMV0FixtureConfig()
	for _, x := range []struct {
		op   string
		want float64
		unit KILFEDSLVMV0Unit
	}{{"add", 7, u}, {"sub", 3, u}, {"div", 2.5, KILFEDSLVMV0Unit{}}, {"mul", 10, KILFEDSLVMV0Unit{Price: 2}}} {
		p := KILFEDSLVMV0FixtureProgram(KILFEDSLVMV0FixtureLiteral(5, u), KILFEDSLVMV0FixtureLiteral(2, u), KILFEDSLVMV0Instruction{Op: x.op})
		v, err := KILFEDSLVMV0Evaluate(c, p, nil, nil)
		if err != nil || v != KILFEDSLVMV0FixtureNumber(x.want, x.unit) {
			t.Fatalf("%s: got %#v, %v", x.op, v, err)
		}
	}
	for _, x := range []struct {
		op   string
		want bool
	}{{"lt", false}, {"gt", true}, {"eq", false}} {
		p := KILFEDSLVMV0FixtureProgram(KILFEDSLVMV0FixtureLiteral(5, u), KILFEDSLVMV0FixtureLiteral(2, u), KILFEDSLVMV0Instruction{Op: x.op})
		v, err := KILFEDSLVMV0Evaluate(c, p, nil, nil)
		if err != nil || v != (KILFEDSLVMV0Value{Kind: KILFEDSLVMV0Boolean, Known: true, Bool: x.want}) {
			t.Fatalf("%s: got %#v %v", x.op, v, err)
		}
	}
}

func TestKILFEDSLVMV0UnknownFiniteAndUnits(t *testing.T) {
	u := KILFEDSLVMV0Unit{Price: 1}
	c := KILFEDSLVMV0FixtureConfig()
	for _, x := range []struct {
		a, b float64
		op   string
	}{{math.NaN(), 1, "add"}, {math.Inf(1), 1, "add"}, {math.MaxFloat64, math.MaxFloat64, "add"}, {1, 0, "div"}, {1, math.Copysign(0, -1), "div"}, {math.NaN(), 1, "lt"}} {
		p := KILFEDSLVMV0FixtureProgram(KILFEDSLVMV0FixtureLiteral(x.a, u), KILFEDSLVMV0FixtureLiteral(x.b, u), KILFEDSLVMV0Instruction{Op: x.op})
		v, err := KILFEDSLVMV0Evaluate(c, p, nil, nil)
		if err != nil || v.Known || v.Number != 0 || v.Bool || v.Kind == "" {
			t.Fatalf("%v: expected explicit unknown: %#v %v", x, v, err)
		}
	}
	for _, op := range []string{"add", "sub", "lt", "gt", "eq"} {
		p := KILFEDSLVMV0FixtureProgram(KILFEDSLVMV0FixtureLiteral(5, u), KILFEDSLVMV0FixtureLiteral(2, KILFEDSLVMV0Unit{Time: 1}), KILFEDSLVMV0Instruction{Op: op})
		if v, err := KILFEDSLVMV0Evaluate(c, p, nil, nil); err != KILFEDSLVMV0ErrType || v != (KILFEDSLVMV0Value{}) {
			t.Fatalf("%s dimension mismatch accepted %#v %v", op, v, err)
		}
	}
	p := KILFEDSLVMV0FixtureProgram(KILFEDSLVMV0FixtureLiteral(2, u), KILFEDSLVMV0FixtureLiteral(1, u), KILFEDSLVMV0Instruction{Op: "gt"}, KILFEDSLVMV0FixtureLiteral(2, u), KILFEDSLVMV0Instruction{Op: "add"})
	if _, err := KILFEDSLVMV0Evaluate(c, p, nil, nil); err != KILFEDSLVMV0ErrType {
		t.Fatalf("boolean coerced to number: %v", err)
	}
	p = KILFEDSLVMV0FixtureProgram(KILFEDSLVMV0FixtureLiteral(2, KILFEDSLVMV0Unit{Price: 8}), KILFEDSLVMV0FixtureLiteral(1, u), KILFEDSLVMV0Instruction{Op: "mul"})
	if _, err := KILFEDSLVMV0Evaluate(c, p, nil, nil); err != KILFEDSLVMV0ErrType {
		t.Fatalf("unit exponent out of bounds accepted: %v", err)
	}
}

func TestKILFEDSLVMV0PointInTime(t *testing.T) {
	c := KILFEDSLVMV0FixtureConfig()
	u := KILFEDSLVMV0Unit{Quantity: 1}
	read := KILFEDSLVMV0Instruction{Op: "read", Input: "volume", Value: KILFEDSLVMV0Value{Kind: KILFEDSLVMV0Numeric, Unit: u}}
	p := KILFEDSLVMV0FixtureProgram(read)
	for _, x := range []struct {
		input   []KILFEDSLVMV0Observation
		known   bool
		wantErr error
	}{
		{nil, false, nil},
		{[]KILFEDSLVMV0Observation{{Value: KILFEDSLVMV0FixtureNumber(0, u), Event: 9, Available: 10}}, true, nil},
		{[]KILFEDSLVMV0Observation{{Value: KILFEDSLVMV0FixtureNumber(8, u), Event: 9, Available: 11}}, false, nil},
		{[]KILFEDSLVMV0Observation{{Value: KILFEDSLVMV0FixtureNumber(8, u), Event: 8, Available: 7}}, false, KILFEDSLVMV0ErrTime},
		{[]KILFEDSLVMV0Observation{{Value: KILFEDSLVMV0FixtureNumber(8, KILFEDSLVMV0Unit{}), Event: 8, Available: 9}}, false, KILFEDSLVMV0ErrType},
	} {
		v, err := KILFEDSLVMV0Evaluate(c, p, map[string][]KILFEDSLVMV0Observation{"volume": x.input}, nil)
		if err != x.wantErr || v.Known != x.known || v.Number != 0 {
			t.Fatalf("time and known-zero: %#v %v", v, err)
		}
	}
}

func TestKILFEDSLVMV0TemporalFixtureAndInputPurity(t *testing.T) {
	c := KILFEDSLVMV0FixtureConfig()
	u := KILFEDSLVMV0Unit{Price: 1}
	p := KILFEDSLVMV0FixtureProgram(KILFEDSLVMV0Instruction{Op: "temporal", Input: "p", Kernel: "sum", Window: 3})
	rows := []KILFEDSLVMV0Observation{
		{Value: KILFEDSLVMV0FixtureNumber(2, u), Event: 1, Available: 2},
		{Value: KILFEDSLVMV0FixtureNumber(3, u), Event: 3, Available: 4},
		{Value: KILFEDSLVMV0FixtureNumber(5, u), Event: 5, Available: 6},
	}
	snapshot := append([]KILFEDSLVMV0Observation(nil), rows...)
	program := append([]KILFEDSLVMV0Instruction(nil), p...)
	calls := 0
	k := map[string]KILFEDSLVMV0Kernel{"sum": {InputUnit: u, OutputUnit: u, Apply: func(v []float64) (float64, error) {
		calls++
		sum := v[0] + v[1] + v[2]
		v[0] = 999
		return sum, nil
	}}}
	for i := 0; i < 2; i++ {
		v, err := KILFEDSLVMV0Evaluate(c, p, map[string][]KILFEDSLVMV0Observation{"p": rows}, k)
		if err != nil || v != KILFEDSLVMV0FixtureNumber(10, u) {
			t.Fatalf("sum %#v %v", v, err)
		}
	}
	if calls != 2 || !reflect.DeepEqual(rows, snapshot) || !reflect.DeepEqual(p, program) {
		t.Fatal("unexpected callback count or mutated input")
	}
	for _, mode := range []string{"late", "missing", "short", "nonfinite", "unordered"} {
		cs := append([]KILFEDSLVMV0Observation(nil), rows...)
		var want error
		switch mode {
		case "late":
			cs[2].Available = 11
		case "missing":
			cs[1].Value.Known = false
		case "short":
			cs = cs[:2]
		case "nonfinite":
			cs[1].Value.Number = math.Inf(1)
		case "unordered":
			cs[1].Event = 1
			want = KILFEDSLVMV0ErrTime
		}
		v, err := KILFEDSLVMV0Evaluate(c, p, map[string][]KILFEDSLVMV0Observation{"p": cs}, k)
		if err != want || v.Known || calls != 2 {
			t.Fatalf("%s: %#v %v called %d", mode, v, err, calls)
		}
	}
	if _, err := KILFEDSLVMV0Evaluate(c, p, map[string][]KILFEDSLVMV0Observation{"p": rows}, nil); err != ErrMissingCallback {
		t.Fatalf("missing kernel %v", err)
	}
	k["sum"] = KILFEDSLVMV0Kernel{InputUnit: u, OutputUnit: u, Apply: func([]float64) (float64, error) { return math.Inf(-1), nil }}
	if v, err := KILFEDSLVMV0Evaluate(c, p, map[string][]KILFEDSLVMV0Observation{"p": rows}, k); err != nil || v.Known {
		t.Fatalf("nonfinite callback %#v %v", v, err)
	}
	boom := errors.New("fixture failure")
	k["sum"] = KILFEDSLVMV0Kernel{InputUnit: u, OutputUnit: u, Apply: func([]float64) (float64, error) { return 8, boom }}
	if v, err := KILFEDSLVMV0Evaluate(c, p, map[string][]KILFEDSLVMV0Observation{"p": rows}, k); err != boom || v != (KILFEDSLVMV0Value{}) {
		t.Fatalf("fixture error became valid result %#v %v", v, err)
	}
}

func TestKILFEDSLVMV0ProgramShapeAndBudget(t *testing.T) {
	c := KILFEDSLVMV0FixtureConfig()
	u := KILFEDSLVMV0Unit{}
	v := KILFEDSLVMV0FixtureLiteral(3, u)
	for _, p := range [][]KILFEDSLVMV0Instruction{
		nil, {v}, {{Op: "start"}, v}, KILFEDSLVMV0FixtureProgram(v, v),
		KILFEDSLVMV0FixtureProgram(v, KILFEDSLVMV0Instruction{Op: "end"}),
		KILFEDSLVMV0FixtureProgram(v, KILFEDSLVMV0Instruction{Op: "add", Window: 1}),
		KILFEDSLVMV0FixtureProgram(v, KILFEDSLVMV0Instruction{Op: "not_allowed"}),
		KILFEDSLVMV0FixtureProgram(KILFEDSLVMV0Instruction{Op: "add"}),
	} {
		if got, err := KILFEDSLVMV0Evaluate(c, p, nil, nil); err == nil || got != (KILFEDSLVMV0Value{}) {
			t.Fatalf("accepted invalid program %#v -> %#v %v", p, got, err)
		}
	}
	p := KILFEDSLVMV0FixtureProgram(v, v, KILFEDSLVMV0Instruction{Op: "add"})
	for _, cfg := range []KILFEDSLVMV0Config{
		{MaxSteps: 4, MaxStack: 8, MaxVector: 8, Decision: 10},
		{MaxSteps: 20, MaxStack: 1, MaxVector: 8, Decision: 10},
		{MaxSteps: 20, MaxStack: -1, MaxVector: 8, Decision: 10},
	} {
		if _, err := KILFEDSLVMV0Evaluate(cfg, p, nil, nil); err == nil {
			t.Fatal("budget accepted")
		}
	}
	c.MaxVector = 1
	p = KILFEDSLVMV0FixtureProgram(KILFEDSLVMV0Instruction{Op: "temporal", Input: "p", Kernel: "sum", Window: 2})
	if _, err := KILFEDSLVMV0Evaluate(c, p, nil, nil); err != KILFEDSLVMV0ErrBudget {
		t.Fatalf("oversized vector: %v", err)
	}
}

func TestKILFEDSLVMV0LegacyCompatibility(t *testing.T) {
	calls := 0
	cb := map[string]func([]float64) float64{"sum": func(x []float64) float64 { calls++; v := x[0] + x[1]; x[0] = 99; return v }}
	v := NewKILFEDSLVMV0(10, 100, cb)
	delete(cb, "sum")
	for i := 0; i < 2; i++ {
		if err := v.Execute([]string{"push 1", "push 2", "cb:sum"}); err != nil || !reflect.DeepEqual(v.Stack(), []float64{1, 2, 3}) {
			t.Fatalf("legacy sum %v %v", v.Stack(), err)
		}
	}
	if err := v.Execute([]string{"push NaN", "push 2", "cb:sum"}); err != nil || !math.IsNaN(v.Stack()[2]) || calls != 2 {
		t.Fatalf("legacy missing reaches callback: %v", err)
	}
	if err := v.Execute([]string{"push 5", "push 2", "sub"}); err != nil || !reflect.DeepEqual(v.Stack(), []float64{3}) {
		t.Fatalf("legacy sub %v %v", v.Stack(), err)
	}
	if err := v.Execute([]string{"push 2", "push 3", "add", "push 4", "sub"}); err != nil || !reflect.DeepEqual(v.Stack(), []float64{1}) {
		t.Fatalf("legacy arithmetic %v %v", v.Stack(), err)
	}
	if err := v.Execute([]string{"push 7", "push 8", "push 9"}); err != nil || !reflect.DeepEqual(v.Stack(), []float64{7, 8, 9}) {
		t.Fatalf("legacy stack %v %v", v.Stack(), err)
	}
	if err := v.Execute([]string{"add"}); err != ErrStackUnderflow || len(v.Stack()) != 0 {
		t.Fatalf("legacy underflow %v %v", v.Stack(), err)
	}
	if err := v.Execute([]string{"push 5", "push 0", "div"}); err != nil || !math.IsNaN(v.Stack()[0]) {
		t.Fatalf("legacy div0 %v %v", v.Stack(), err)
	}
	for _, p := range [][]string{{"push 1", "add extra"}, {"start", "push 1"}, {"push 1", "cb:missing"}, {"push 1", "push 2", "gt", "push 1", "add"}, {"push 1", "add"}} {
		if err := v.Execute(p); err == nil || len(v.Stack()) != 0 {
			t.Fatalf("invalid legacy partial result: %v %v", v.Stack(), err)
		}
	}
	if err := v.Execute([]string{"start", "push 7", "end"}); err != nil || !reflect.DeepEqual(v.Stack(), []float64{7}) {
		t.Fatalf("legacy marked %v %v", v.Stack(), err)
	}
	copyStack := v.Stack()
	copyStack[0] = 99
	if v.Stack()[0] != 7 {
		t.Fatal("legacy returned mutable stack")
	}
	if err := NewKILFEDSLVMV0(10, 2, nil).Execute([]string{"push 1", "push 2", "add"}); err != ErrStepBudgetExceeded {
		t.Fatalf("step %v", err)
	}
	if err := NewKILFEDSLVMV0(-1, 2, nil).Execute([]string{"push 1"}); err != KILFEDSLVMV0ErrBudget {
		t.Fatalf("negative budget %v", err)
	}
}

func TestKILFEDSLVMV0LatePayloadPrefixCausality(t *testing.T) {
	c := KILFEDSLVMV0FixtureConfig()
	u := KILFEDSLVMV0Unit{Price: 1}
	outUnit := KILFEDSLVMV0Unit{Quantity: 1}
	expected := KILFEDSLVMV0Value{Kind: KILFEDSLVMV0Numeric, Unit: u}
	read := KILFEDSLVMV0FixtureProgram(KILFEDSLVMV0Instruction{Op: "read", Input: "p", Value: expected})
	temporal := KILFEDSLVMV0FixtureProgram(KILFEDSLVMV0Instruction{Op: "temporal", Input: "p", Kernel: "sum", Window: 2})
	unknownTemporal := KILFEDSLVMV0Value{Kind: KILFEDSLVMV0Numeric, Unit: outUnit}
	calls := 0
	kernels := map[string]KILFEDSLVMV0Kernel{"sum": {
		InputUnit: u, OutputUnit: outUnit,
		Apply: func(v []float64) (float64, error) { calls++; return v[0] + v[1], nil },
	}}
	// Same event and availability for all variations. The not-yet-visible
	// value and even its invalid schema must not affect the prior result.
	for _, payload := range []KILFEDSLVMV0Value{
		KILFEDSLVMV0FixtureNumber(5, u),
		KILFEDSLVMV0FixtureNumber(-999, u),
		KILFEDSLVMV0FixtureNumber(math.NaN(), u),
		KILFEDSLVMV0FixtureNumber(math.Inf(1), u),
		KILFEDSLVMV0FixtureNumber(5, outUnit),
		KILFEDSLVMV0FixtureNumber(5, KILFEDSLVMV0Unit{Price: 99}),
		{Kind: KILFEDSLVMV0Boolean, Known: true, Bool: true},
		{Kind: "malformed", Known: true, Number: 77, Bool: true},
		{},
	} {
		late := KILFEDSLVMV0Observation{Value: payload, Event: 8, Available: 11}
		got, err := KILFEDSLVMV0Evaluate(c, read, map[string][]KILFEDSLVMV0Observation{"p": {late}}, nil)
		if err != nil || got != expected {
			t.Fatalf("late read payload affected prior result: got %#v %v", got, err)
		}
		first := KILFEDSLVMV0Observation{Value: KILFEDSLVMV0FixtureNumber(2, u), Event: 1, Available: 2}
		got, err = KILFEDSLVMV0Evaluate(c, temporal, map[string][]KILFEDSLVMV0Observation{"p": {first, late}}, kernels)
		if err != nil || got != unknownTemporal || calls != 0 {
			t.Fatalf("late window affected prior result: got %#v %v calls=%d", got, err, calls)
		}
	}
	// The same malformed payload becomes an error only once available.
	row := KILFEDSLVMV0Observation{Value: KILFEDSLVMV0Value{Kind: "malformed"}, Event: 8, Available: 10}
	if got, err := KILFEDSLVMV0Evaluate(c, read, map[string][]KILFEDSLVMV0Observation{"p": {row}}, nil); err != KILFEDSLVMV0ErrType || got != (KILFEDSLVMV0Value{}) {
		t.Fatalf("eligible malformed read accepted: %#v %v", got, err)
	}
	first := KILFEDSLVMV0Observation{Value: KILFEDSLVMV0FixtureNumber(2, u), Event: 1, Available: 2}
	if got, err := KILFEDSLVMV0Evaluate(c, temporal, map[string][]KILFEDSLVMV0Observation{"p": {first, row}}, kernels); err != KILFEDSLVMV0ErrType || got != (KILFEDSLVMV0Value{}) || calls != 0 {
		t.Fatalf("eligible malformed window accepted: %#v %v calls=%d", got, err, calls)
	}
}
