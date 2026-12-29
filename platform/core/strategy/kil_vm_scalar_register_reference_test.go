package strategy

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func KILVM04TestInput(id string, value float64, unit KILVM04Unit) KILVM04Input {
	event := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	return KILVM04Input{ID: id, Kind: KILVM04SourceObservation, EventAt: event, AvailableAt: event, Unit: unit, Present: true, Value: value}
}

func KILVM04TestRef(i int) KILVM04Operand {
	return KILVM04Operand{Kind: KILVM04OperandInput, Index: i}
}

func KILVM04TestReg(i int, version uint64) KILVM04Operand {
	return KILVM04Operand{Kind: KILVM04OperandRegister, Index: i, Version: version}
}

func KILVM04TestPlan(inputs []KILVM04Input, result KILVM04Unit, instructions ...KILVM04Instruction) KILVM04Plan {
	prog := append([]KILVM04Instruction{{Op: KILVM04OpStart}}, instructions...)
	prog = append(prog, KILVM04Instruction{Op: KILVM04OpEnd})
	return KILVM04Plan{
		Program: prog, Inputs: inputs, ResultUnit: result, MaxSteps: 16, MaxInputs: 8,
		Cutoff: time.Date(2025, 1, 1, 0, 1, 0, 0, time.UTC),
	}
}

func KILVM04TestBinary(a, b float64, op KILVM04OpCode) KILVM04Plan {
	u := KILVM04Unit{}
	return KILVM04TestPlan([]KILVM04Input{KILVM04TestInput("a", a, u), KILVM04TestInput("b", b, u)}, u,
		KILVM04Instruction{Op: op, Dst: 0, S0: KILVM04TestRef(0), S1: KILVM04TestRef(1)})
}

func KILVM04TestKnown(t *testing.T, p KILVM04Plan, value float64, version uint64) {
	t.Helper()
	result, err := KILVM04Execute(p)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := result.Slots[0]
	if !s.Occupied || !s.Known || !KILVM04Finite(s.Value) || s.Value != value || s.Version != version ||
		s.Unit != p.ResultUnit || s.Reason != KILVM04Known || result.Slots[1] != (KILVM04Slot{}) {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func KILVM04TestUnknown(t *testing.T, p KILVM04Plan, reason KILVM04Reason) {
	t.Helper()
	result, err := KILVM04Execute(p)
	if err != nil {
		t.Fatalf("valid program unexpectedly rejected: %v", err)
	}
	s := result.Slots[0]
	if !s.Occupied || s.Known || !math.IsNaN(s.Value) || s.Reason != reason || s.Unit != p.ResultUnit {
		t.Fatalf("expected explicit UNKNOWN (%v), got %#v", reason, s)
	}
}

func KILVM04TestInvalid(t *testing.T, p KILVM04Plan) {
	t.Helper()
	result, err := KILVM04Execute(p)
	if err != KILVM04ErrInvalidProgram || result != (KILVM04RegSet{}) {
		t.Fatalf("expected no partial result, got %#v %v", result, err)
	}
}

func TestKILVM04ReferenceOHLC(t *testing.T) {
	u := KILVM04Unit{Price: 1}
	// Independent hand reference: (close-open)/(high-low) = 1/2.
	inputs := []KILVM04Input{
		KILVM04TestInput("close", 11, u), KILVM04TestInput("open", 10, u),
		KILVM04TestInput("high", 12, u), KILVM04TestInput("low", 10, u),
	}
	p := KILVM04TestPlan(inputs, KILVM04Unit{},
		KILVM04Instruction{Op: KILVM04OpSub, Dst: 0, S0: KILVM04TestRef(0), S1: KILVM04TestRef(1), Unit: u},
		KILVM04Instruction{Op: KILVM04OpSub, Dst: 1, S0: KILVM04TestRef(2), S1: KILVM04TestRef(3), Unit: u},
		KILVM04Instruction{Op: KILVM04OpDiv, Dst: 0, S0: KILVM04TestReg(0, 1), S1: KILVM04TestReg(1, 2)},
	)
	KILVM04TestKnown(t, p, 0.5, 3)
	// Swap to Reg1/Reg0: ordered reads must come from the old snapshot.
	p.Program[3].S0, p.Program[3].S1 = p.Program[3].S1, p.Program[3].S0
	KILVM04TestKnown(t, p, 2, 3)
	// Restore, then denominator zero. Unknown is not a numeric zero.
	p.Program[3].S0, p.Program[3].S1 = p.Program[3].S1, p.Program[3].S0
	p.Inputs[2].Value = 10
	KILVM04TestUnknown(t, p, KILVM04Domain)
}

func TestKILVM04ReferenceOrderedAndOverwrite(t *testing.T) {
	p := KILVM04TestBinary(9, 4, KILVM04OpSub)
	KILVM04TestKnown(t, p, 5, 1)
	p.Program[1].S0, p.Program[1].S1 = p.Program[1].S1, p.Program[1].S0
	KILVM04TestKnown(t, p, -5, 1)
	p = KILVM04TestPlan(p.Inputs, KILVM04Unit{},
		KILVM04Instruction{Op: KILVM04OpAdd, Dst: 0, S0: KILVM04TestRef(0), S1: KILVM04TestRef(1)},
		KILVM04Instruction{Op: KILVM04OpSub, Dst: 0, S0: KILVM04TestReg(0, 1), S1: KILVM04TestReg(0, 1)},
		KILVM04Instruction{Op: KILVM04OpAdd, Dst: 0, S0: KILVM04TestRef(1), S1: KILVM04TestReg(0, 2)},
	)
	KILVM04TestKnown(t, p, 4, 3)
	// Overwritten register version cannot be read despite matching slot index.
	p.Program[3].S1.Version = 1
	KILVM04TestInvalid(t, p)
}

func TestKILVM04ReferenceMaskNumericUnknown(t *testing.T) {
	KILVM04TestKnown(t, KILVM04TestBinary(5, 3, KILVM04OpMask), 1, 1)
	KILVM04TestKnown(t, KILVM04TestBinary(3, 4, KILVM04OpMul), 12, 1)
	for _, p := range []KILVM04Plan{
		KILVM04TestBinary(4, 0, KILVM04OpDiv),
		KILVM04TestBinary(4, math.Copysign(0, -1), KILVM04OpDiv),
		KILVM04TestBinary(math.MaxFloat64, 2, KILVM04OpMul),
		KILVM04TestBinary(math.MaxFloat64, math.MaxFloat64, KILVM04OpAdd),
		KILVM04TestBinary(5.5, 3, KILVM04OpMask),
		KILVM04TestBinary(2147483648, 3, KILVM04OpMask),
		KILVM04TestBinary(-2147483649, 3, KILVM04OpMask),
		KILVM04TestBinary(math.NaN(), 3, KILVM04OpMask),
		KILVM04TestBinary(math.Inf(1), 1, KILVM04OpDiv),
		KILVM04TestBinary(0, math.Inf(1), KILVM04OpDiv),
		KILVM04TestBinary(1, math.Inf(-1), KILVM04OpMul),
	} {
		KILVM04TestUnknown(t, p, KILVM04Domain)
	}
	// Zero can also be an actual known output and is not confused with missing.
	KILVM04TestKnown(t, KILVM04TestBinary(1, 1, KILVM04OpSub), 0, 1)
}

func TestKILVM04ReferenceAvailabilityAndFrozenKernel(t *testing.T) {
	p := KILVM04TestBinary(8, 2, KILVM04OpDiv)
	p.Inputs[1].Kind = KILVM04SourceFrozenKernel
	p.Inputs[1].AvailableAt = p.Cutoff
	KILVM04TestKnown(t, p, 4, 1)
	p.Inputs[1].AvailableAt = p.Cutoff.Add(time.Nanosecond)
	KILVM04TestUnknown(t, p, KILVM04Late)
	p.Inputs[1].AvailableAt = p.Cutoff
	p.Inputs[1].Present = false
	KILVM04TestUnknown(t, p, KILVM04Missing)
	p.Inputs[1].Present = true
	p.Inputs[1].AvailableAt = p.Inputs[1].EventAt.Add(-time.Nanosecond)
	KILVM04TestInvalid(t, p)
	p.Inputs[1].AvailableAt = p.Cutoff.In(time.FixedZone("not UTC", 0))
	KILVM04TestInvalid(t, p)
	p.Inputs[1].AvailableAt = p.Cutoff
	p.Cutoff = time.Time{}
	KILVM04TestInvalid(t, p)
}

func TestKILVM04ReferenceUnitValidation(t *testing.T) {
	price := KILVM04Unit{Price: 1}
	quantity := KILVM04Unit{Quantity: 1}
	product := KILVM04Unit{Price: 1, Quantity: 1}
	inputs := []KILVM04Input{KILVM04TestInput("price", 5, price), KILVM04TestInput("qty", 3, quantity)}
	p := KILVM04TestPlan(inputs, product,
		KILVM04Instruction{Op: KILVM04OpMul, Dst: 0, S0: KILVM04TestRef(0), S1: KILVM04TestRef(1), Unit: product})
	KILVM04TestKnown(t, p, 15, 1)
	p.Program[1].Op = KILVM04OpAdd
	KILVM04TestInvalid(t, p)
	p.Program[1].Op = KILVM04OpSub
	p.Inputs[1].Present = false
	KILVM04TestInvalid(t, p)
	p.Program[1].Op = KILVM04OpMask
	KILVM04TestInvalid(t, p)
	p.Program[1].Op = KILVM04OpMul
	p.Program[1].Unit = price
	KILVM04TestInvalid(t, p)
	p.Program[1].Unit = product
	p.Inputs[0].Unit = KILVM04Unit{Price: 16}
	p.Inputs[1].Unit = KILVM04Unit{Price: 1}
	KILVM04TestInvalid(t, p)
}

func TestKILVM04ReferenceStructureAndResourcePlan(t *testing.T) {
	invalid := []func(*KILVM04Plan){
		func(p *KILVM04Plan) { p.Program = nil },
		func(p *KILVM04Plan) { p.Program[0].Op = KILVM04OpAdd },
		func(p *KILVM04Plan) { p.Program[0].Dst = 1 },
		func(p *KILVM04Plan) { p.Program[2].Op = KILVM04OpAdd },
		func(p *KILVM04Plan) { p.Program[1].Op = KILVM04OpStart },
		func(p *KILVM04Plan) { p.Program[1].Op = KILVM04OpEnd },
		func(p *KILVM04Plan) { p.Program[1].Op = KILVM04OpCode(255) },
		func(p *KILVM04Plan) { p.Program[1].Dst = 1 },
		func(p *KILVM04Plan) { p.Program[1].Dst = -1 },
		func(p *KILVM04Plan) { p.Program[1].S0.Index = -1 },
		func(p *KILVM04Plan) { p.Program[1].S0.Index = 2 },
		func(p *KILVM04Plan) { p.Program[1].S0.Kind = 0 },
		func(p *KILVM04Plan) { p.Program[1].S0.Version = 1 },
		func(p *KILVM04Plan) { p.Program[1].S0 = KILVM04TestReg(0, 1) },
		func(p *KILVM04Plan) { p.MaxSteps = 2 },
		func(p *KILVM04Plan) { p.MaxSteps = KILVM04MaxSteps + 1 },
		func(p *KILVM04Plan) { p.MaxInputs = 1 },
		func(p *KILVM04Plan) { p.MaxInputs = KILVM04MaxInputs + 1 },
		func(p *KILVM04Plan) { p.Inputs[1].ID = p.Inputs[0].ID },
		func(p *KILVM04Plan) { p.Inputs[1].Kind = 0 },
		func(p *KILVM04Plan) { p.ResultUnit = KILVM04Unit{Price: 1} },
	}
	for i, alter := range invalid {
		p := KILVM04TestBinary(8, 2, KILVM04OpDiv)
		alter(&p)
		result, err := KILVM04Execute(p)
		if err != KILVM04ErrInvalidProgram || result != (KILVM04RegSet{}) {
			t.Fatalf("invalid case %d: got %#v %v", i, result, err)
		}
	}
	// After valid steps, overflow of register capacity and a terminal Reg1
	// must both fail closed, never leave a partially accepted result.
	unit := KILVM04Unit{}
	ins := KILVM04Instruction{Op: KILVM04OpAdd, S0: KILVM04TestRef(0), S1: KILVM04TestRef(1)}
	other := ins
	other.Dst = 1
	in := []KILVM04Input{KILVM04TestInput("a", 4, unit), KILVM04TestInput("b", 3, unit)}
	KILVM04TestInvalid(t, KILVM04TestPlan(in, unit, ins, other))
	KILVM04TestInvalid(t, KILVM04TestPlan(in, unit, ins, other, ins))
}

func TestKILVM04ReferenceDeterministicNoMutation(t *testing.T) {
	p := KILVM04TestBinary(8, 2, KILVM04OpDiv)
	originalInput := append([]KILVM04Input(nil), p.Inputs...)
	originalProgram := append([]KILVM04Instruction(nil), p.Program...)
	first, err := KILVM04Execute(p)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		got, err := KILVM04Execute(p)
		if err != nil || got != first {
			t.Fatalf("non deterministic: %#v %v", got, err)
		}
	}
	if !reflect.DeepEqual(p.Inputs, originalInput) || !reflect.DeepEqual(p.Program, originalProgram) {
		t.Fatal("caller-owned input mutated")
	}
	// Returned values are detached from caller input, including knownness.
	first.Slots[0].Known = false
	KILVM04TestKnown(t, p, 4, 1)
}

func TestKILVM04ReferenceReg1OverwriteAndClear(t *testing.T) {
	unit := KILVM04Unit{}
	in := []KILVM04Input{
		KILVM04TestInput("close", 9, unit),
		KILVM04TestInput("open", 4, unit),
	}
	p := KILVM04TestPlan(in, unit,
		KILVM04Instruction{Op: KILVM04OpAdd, Dst: 0, S0: KILVM04TestRef(0), S1: KILVM04TestRef(1)},
		KILVM04Instruction{Op: KILVM04OpSub, Dst: 1, S0: KILVM04TestRef(0), S1: KILVM04TestRef(1)},
		KILVM04Instruction{Op: KILVM04OpAdd, Dst: 1, S0: KILVM04TestReg(1, 2), S1: KILVM04TestReg(1, 2)},
		KILVM04Instruction{Op: KILVM04OpDiv, Dst: 0, S0: KILVM04TestReg(1, 3), S1: KILVM04TestReg(0, 1)},
	)
	KILVM04TestKnown(t, p, 10.0/13.0, 4)
	p.Program[4].S0 = KILVM04TestReg(1, 2)
	KILVM04TestInvalid(t, p)
	p.Program[4].S0 = KILVM04TestReg(1, 3)
	p.Program[5] = KILVM04Instruction{Op: KILVM04OpAdd, Dst: 0, S0: KILVM04TestReg(1, 3), S1: KILVM04TestReg(0, 4)}
	p.Program = append(p.Program, KILVM04Instruction{Op: KILVM04OpEnd})
	KILVM04TestInvalid(t, p)
}

func TestKILVM04ReferenceUnknownDeterminism(t *testing.T) {
	p := KILVM04TestBinary(1, math.Copysign(0, -1), KILVM04OpDiv)
	first, err := KILVM04Execute(p)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		got, err := KILVM04Execute(p)
		if err != nil || math.Float64bits(got.Slots[0].Value) != math.Float64bits(first.Slots[0].Value) ||
			got.Slots[0].Known || got.Slots[0].Reason != first.Slots[0].Reason ||
			got.Slots[0].Version != first.Slots[0].Version || got.Slots[1] != (KILVM04Slot{}) {
			t.Fatalf("UNKNOWN replay mismatch: %#v %v", got, err)
		}
	}
}

func TestKILVM04ReferenceUnknownThroughRegisters(t *testing.T) {
	u := KILVM04Unit{}
	for _, mode := range []struct {
		name   string
		reason KILVM04Reason
	}{{"missing", KILVM04Missing}, {"late", KILVM04Late}} {
		t.Run(mode.name, func(t *testing.T) {
			inputs := []KILVM04Input{
				KILVM04TestInput("unknown", 7, u),
				KILVM04TestInput("known", 3, u),
				KILVM04TestInput("other", 8, u),
			}
			p := KILVM04TestPlan(inputs, u,
				KILVM04Instruction{Op: KILVM04OpAdd, Dst: 0, S0: KILVM04TestRef(1), S1: KILVM04TestRef(2)},
				KILVM04Instruction{Op: KILVM04OpAdd, Dst: 1, S0: KILVM04TestRef(0), S1: KILVM04TestRef(1)},
				KILVM04Instruction{Op: KILVM04OpDiv, Dst: 0, S0: KILVM04TestReg(0, 1), S1: KILVM04TestReg(1, 2)},
				KILVM04Instruction{Op: KILVM04OpAdd, Dst: 0, S0: KILVM04TestReg(0, 3), S1: KILVM04TestReg(0, 3)},
			)
			switch mode.name {
			case "missing":
				p.Inputs[0].Present = false
			case "late":
				p.Inputs[0].AvailableAt = p.Cutoff.Add(time.Nanosecond)
			}
			KILVM04TestUnknown(t, p, mode.reason)
			got, err := KILVM04Execute(p)
			if err != nil || got.Slots[0].Version != 4 || got.Slots[1] != (KILVM04Slot{}) {
				t.Fatalf("UNKNOWN did not overwrite and clear as specified: %#v, %v", got, err)
			}
		})
	}
}
