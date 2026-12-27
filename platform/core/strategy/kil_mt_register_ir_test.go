package strategy

import "testing"

func TestKILMT01PriceRangeFormula(t *testing.T) {
	// Simple formula: ((price + 5) / 3)
	// BR: r0 = const 10 (price placeholder), r1 = ADD r0, const(5), r2 = DIV r1, const(3)
	instrs := []KILMT01Instruction{
		KILMT01MakeInstruction(KILMT01OpConst, 0, KILMT01LitOperand(10)),
		KILMT01MakeInstruction(KILMT01OpAdd, 1, KILMT01RegOperand(0), KILMT01LitOperand(5)),
		KILMT01MakeInstruction(KILMT01OpDiv, 2, KILMT01RegOperand(1), KILMT01LitOperand(3)),
	}
	regs, err := KILMT01ExecuteSequence(instrs, 10, 10)
	if err != nil {
		t.Fatalf("execution failed: %v", err)
	}
	want := int64((10 + 5) / 3)
	if val, ok := regs[2]; !ok || val != want {
		t.Fatalf("unexpected result: got %v want %v", val, want)
	}
}

func TestKILMT01OverwriteAndReadOld(t *testing.T) {
	instrs := []KILMT01Instruction{
		KILMT01MakeInstruction(KILMT01OpConst, 0, KILMT01LitOperand(1)),
		KILMT01MakeInstruction(KILMT01OpConst, 0, KILMT01LitOperand(2)), // overwrite reg0
		KILMT01MakeInstruction(KILMT01OpAdd, 1, KILMT01RegOperand(0), KILMT01LitOperand(3)),
	}
	// The third instruction reads the latest value of reg0 (2)
	regs, err := KILMT01ExecuteSequence(instrs, 10, 10)
	if err != nil {
		t.Fatalf("execution failed: %v", err)
	}
	if val, ok := regs[1]; !ok || val != 5 {
		t.Fatalf("unexpected add result: got %v, want 5", val)
	}
}

func TestKILMT01ReadBeforeWrite(t *testing.T) {
	instrs := []KILMT01Instruction{
		KILMT01MakeInstruction(KILMT01OpAdd, 0, KILMT01RegOperand(0), KILMT01RegOperand(1)),
	}
	if _, err := KILMT01ExecuteSequence(instrs, 10, 10); err == nil {
		t.Fatalf("expected error for read-before-write, got nil")
	}
}

func TestKILMT01WrongArity(t *testing.T) {
	instrs := []KILMT01Instruction{
		KILMT01MakeInstruction(KILMT01OpAdd, 0, KILMT01RegOperand(0)), // missing one operand
	}
	if _, err := KILMT01ExecuteSequence(instrs, 10, 10); err == nil {
		t.Fatalf("expected arity error, got nil")
	}
}

func TestKILMT01TerminalStableID(t *testing.T) {
	instr := KILMT01MakeInstruction(KILMT01OpAdd, 0, KILMT01RegOperand(0), KILMT01RegOperand(1))
	if instr.ResultVersion != 0 {
		t.Fatalf("expected result version 0 before execution")
	}
}
