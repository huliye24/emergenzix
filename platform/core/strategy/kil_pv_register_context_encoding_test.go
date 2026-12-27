package strategy

import "testing"

func TestKILPV01EncodeDeterministicAndDistinct(t *testing.T) {
	ctx1 := KILPV01RegisterProgramContext{
		Opcode:       "ADD",
		OperandKinds: []string{"INT", "REG"},
		OperandIDs:   []int{1, 2},
		Reg0Occupied: true,
		Reg0Def:      10,
		Reg1Occupied: false,
		Reg1Def:      0,
		Units:        []string{"USD"},
		Budget:       5,
		CallerPool:   "poolA",
	}

	ctx2 := KILPV01RegisterProgramContext{
		Opcode:       "MUL",
		OperandKinds: []string{"INT", "REG"},
		OperandIDs:   []int{1, 2},
		Reg0Occupied: true,
		Reg0Def:      10,
		Reg1Occupied: false,
		Reg1Def:      0,
		Units:        []string{"USD"},
		Budget:       5,
		CallerPool:   "poolA",
	}

	enc1 := KILPV01Encode(ctx1)
	enc2 := KILPV01Encode(ctx2)

	if enc1 == enc2 {
		t.Fatal("encodings of different opcodes should differ; got", enc1)
	}

	// Re-encoding equality check
	if enc1 != KILPV01Encode(ctx1) {
		t.Fatal("encoding not deterministic")
	}

	// Test working with zero fields
	ctxZero := KILPV01RegisterProgramContext{}
	zeroEnc := KILPV01Encode(ctxZero)
	if zeroEnc == "" {
		t.Fatal("encoding zero context should not be empty")
	}

	// KILPV01StateHash should be 64 hex chars
	h := KILPV01StateHash(ctx1)
	if len(h) != 64 {
		t.Fatalf("invalid hash length %d", len(h))
	}

	// Ensure KILPV01StateHash is deterministic
	if h != KILPV01StateHash(ctx1) {
		t.Fatal("hash not deterministic")
	}
}

func TestKILPV01Equal(t *testing.T) {
	a := KILPV01RegisterProgramContext{Opcode: "ADD", OperandKinds: []string{"INT"}, OperandIDs: []int{1}}
	b := KILPV01RegisterProgramContext{Opcode: "ADD", OperandKinds: []string{"INT"}, OperandIDs: []int{1}}
	if !KILPV01Equal(a, b) {
		t.Fatal("equal structs reported as unequal")
	}
	b.OperandIDs[0] = 2
	if KILPV01Equal(a, b) {
		t.Fatal("unequal structs reported as equal")
	}
}
