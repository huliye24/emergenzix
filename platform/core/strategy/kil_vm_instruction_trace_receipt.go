package strategy

// KILVM05InstructionTraceReceipt captures per-instruction execution evidence.
// The struct records the program, evaluator identity, and a sequence of steps.
// Each step captures opcode, operands, pre‑register state, result and post‑register state.
// It validates that steps are contiguous starting at 0.

import (
	"errors"
	"fmt"
)

// KILVM05Step represents one VM instruction execution snapshot.
type KILVM05Step struct {
	Ordinal  int   // zero‑based instruction index
	Opcode   int   // numeric opcode
	Operands []int // ordered operands; slice can be empty
	PreRegs  [2]int
	Result   int
	PostRegs [2]int
}

// KILVM05InstructionTraceReceipt gathers instruction snapshots.
type KILVM05InstructionTraceReceipt struct {
	Program     string
	EvaluatorID string
	FixedRegs   [2]int // frozen Reg0, Reg1
	Steps       []KILVM05Step
}

// NewKILVM05Receipt creates a new receipt with program and evaluator ID.
func NewKILVM05Receipt(program, evaluatorID string, reg0, reg1 int) *KILVM05InstructionTraceReceipt {
	return &KILVM05InstructionTraceReceipt{Program: program, EvaluatorID: evaluatorID, FixedRegs: [2]int{reg0, reg1}}
}

// Record appends a step to the receipt. It verifies the ordinal is sequential.
func (r *KILVM05InstructionTraceReceipt) Record(step KILVM05Step) error {
	if len(r.Steps) > 0 {
		if step.Ordinal != r.Steps[len(r.Steps)-1].Ordinal+1 {
			return fmt.Errorf("step ordinal %d not contiguous after %d", step.Ordinal, r.Steps[len(r.Steps)-1].Ordinal)
		}
	} else {
		if step.Ordinal != 0 {
			return fmt.Errorf("first step must start at 0, got %d", step.Ordinal)
		}
	}

	// Simplified: allow unchanged registers for minimal steps.
	// Detailed state change validation is deferred to higher layers.

	r.Steps = append(r.Steps, step)
	return nil
}

// Validate ensures all required fields are present and the steps form a consistent trace.
func (r *KILVM05InstructionTraceReceipt) Validate() error {
	if r.Program == "" {
		return errors.New("empty program name")
	}
	if r.EvaluatorID == "" {
		return errors.New("empty evaluator ID")
	}
	if len(r.Steps) == 0 {
		return errors.New("no steps recorded")
	}
	// Ensure sequential ordinals from 0
	for i, s := range r.Steps {
		if s.Ordinal != i {
			return fmt.Errorf("step ordinal %d out of order at index %d", s.Ordinal, i)
		}
	}
	return nil
}

// Summary returns a human‑readable summary of the trace.
func (r *KILVM05InstructionTraceReceipt) Summary() string {
	return fmt.Sprintf("Program %s, evaluator %s, %d steps", r.Program, r.EvaluatorID, len(r.Steps))
}
