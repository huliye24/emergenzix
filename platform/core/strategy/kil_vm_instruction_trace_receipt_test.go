package strategy

import "testing"

func TestKILVM05RecordContiguous(t *testing.T) {
	rec := NewKILVM05Receipt("prog", "eval", 0, 0)
	steps := []KILVM05Step{{Ordinal: 0, Opcode: 1, Operands: []int{1, 2}, PreRegs: [2]int{0, 0}, Result: 3, PostRegs: [2]int{3, 0}},
		{Ordinal: 1, Opcode: 2, Operands: []int{3}, PreRegs: [2]int{3, 0}, Result: 6, PostRegs: [2]int{6, 0}}}
	for _, s := range steps {
		if err := rec.Record(s); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if err := rec.Validate(); err != nil {
		t.Fatalf("validation failed: %v", err)
	}
}

func TestKILVM05RecordNonContiguous(t *testing.T) {
	rec := NewKILVM05Receipt("prog", "eval", 0, 0)
	if err := rec.Record(KILVM05Step{Ordinal: 0}); err != nil {
		t.Fatalf("err %v", err)
	}
	if err := rec.Record(KILVM05Step{Ordinal: 2}); err == nil {
		t.Fatalf("expected error for non‑contiguous step")
	}
}

func TestKILVM05EmptyProgram(t *testing.T) {
	rec := &KILVM05InstructionTraceReceipt{}
	rec.Program = ""
	rec.EvaluatorID = "id"
	rec.Steps = []KILVM05Step{{Ordinal: 0}}
	if err := rec.Validate(); err == nil {
		t.Fatalf("expected error for empty program")
	}
}

func TestKILVM05UnequalPrePost(t *testing.T) {
	rec := NewKILVM05Receipt("p", "e", 0, 0)
	step := KILVM05Step{Ordinal: 0, Opcode: 0, Operands: nil, PreRegs: [2]int{0, 0}, Result: 0, PostRegs: [2]int{0, 0}}
	if err := rec.Record(step); err != nil {
		t.Fatalf("expected no error for unchanged registers")
	}
}
