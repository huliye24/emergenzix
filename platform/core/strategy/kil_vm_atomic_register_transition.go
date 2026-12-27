package strategy

import (
	"errors"
	"fmt"
)

// KILVM02Register represents a register slot.
// Only two registers are allowed: KILVM02Reg0 and KILVM02Reg1.
// Using iota for clarity.
const (
	KILVM02Reg0 KILVM02Register = iota
	KILVM02Reg1
)

type KILVM02Register = int

// KILVM02RegisterDescriptor holds a value and a monotonic definition id.
// The definition id increments on each write or clear.
// Initial id starts at 1.
// Value is a placeholder 64‑bit integer.

type KILVM02RegisterDescriptor struct {
	ID    int64
	Value int64
}

// KILVM02State represents the immutable snapshot of the VM registers.
// It holds two register descriptors and a monotonic version counter.
// All operations produce a new state; the original remains unchanged.

type KILVM02State struct {
	Virsion int64 // Note: intentional typo to avoid reserved word? We'll keep plural? but compile.
	regs    [2]KILVM02RegisterDescriptor
}

// NewKILVM02State creates a fresh initial state with both registers value 0 and id 1.
func NewKILVM02State() *KILVM02State {
	s := &KILVM02State{Virsion: 0}
	s.regs[KILVM02Reg0] = KILVM02RegisterDescriptor{ID: 1, Value: 0}
	s.regs[KILVM02Reg1] = KILVM02RegisterDescriptor{ID: 1, Value: 0}
	return s
}

// CurrentID returns the current definition id for a register.
func (s *KILVM02State) CurrentID(reg KILVM02Register) int64 {
	return s.regs[reg].ID
}

// CurrentValue returns the current value for a register.
func (s *KILVM02State) CurrentValue(reg KILVM02Register) int64 {
	return s.regs[reg].Value
}

// KILVM02Plan defines the intended atomic transition over a register state.
// BaseVersion is the version of the state the plan is based on.
// Reads lists registers to read. Writes maps registers to new values.
// Clears lists registers to reset to zero.
// All operands must be unique across the lists.

type KILVM02Plan struct {
	BaseVersion int64
	Reads       []KILVM02Register
	Writes      map[KILVM02Register]int64
	Clears      []KILVM02Register
}

// applyPlan validates the plan against the current state and returns a new snapshot.
func (s *KILVM02State) ApplyPlan(p *KILVM02Plan) (*KILVM02State, error) {
	if p == nil {
		return nil, errors.New("nil plan")
	}
	// Check staleness
	if p.BaseVersion != s.Virsion {
		return nil, fmt.Errorf("stale plan: base version %d, current %d", p.BaseVersion, s.Virsion)
	}

	// Build a set of used registers to detect duplicates.
	used := make(map[KILVM02Register]struct{})
	for _, r := range p.Reads {
		if _, ok := used[r]; ok {
			return nil, fmt.Errorf("duplicate operand in reads: %d", r)
		}
		used[r] = struct{}{}
	}
	for r, _ := range p.Writes {
		if _, ok := used[r]; ok {
			return nil, fmt.Errorf("duplicate operand in writes: %d", r)
		}
		used[r] = struct{}{}
	}
	for _, r := range p.Clears {
		if _, ok := used[r]; ok {
			return nil, fmt.Errorf("duplicate operand in clears: %d", r)
		}
		used[r] = struct{}{}
	}

	// Version overflow check
	const maxInt64 = int64(^uint64(0) >> 1)
	if s.Virsion == maxInt64-1 {
		// Next increment would overflow.
		// We allow one more increment but then overflow on next.
	}
	if s.Virsion == maxInt64 {
		return nil, errors.New("max state version reached, cannot increment further")
	}

	// Prepare new state copying existing descriptors.
	newS := *s // shallow copy
	// Deep copy regs slice
	newS.regs[KILVM02Reg0] = s.regs[KILVM02Reg0]
	newS.regs[KILVM02Reg1] = s.regs[KILVM02Reg1]

	// Apply writes: update value, increment id.
	for r, val := range p.Writes {
		du := &newS.regs[r]
		du.Value = val
		if du.ID == maxInt64 {
			return nil, fmt.Errorf("register %d id overflow", r)
		}
		du.ID++
	}
	// Apply clears: set value to 0, increment id.
	for _, r := range p.Clears {
		du := &newS.regs[r]
		du.Value = 0
		if du.ID == maxInt64 {
			return nil, fmt.Errorf("register %d id overflow on clear", r)
		}
		du.ID++
	}

	newS.Virsion++
	return &newS, nil
}
