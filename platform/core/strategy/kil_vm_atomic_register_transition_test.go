package strategy

import (
	"math"
	"testing"
)

func TestKILVM02OrderedRead(t *testing.T) {
	s0 := NewKILVM02State()
	// write initial values
	plan0 := &KILVM02Plan{BaseVersion: s0.Virsion, Writes: map[KILVM02Register]int64{KILVM02Reg0: 10, KILVM02Reg1: 20}}
	s1, err := s0.ApplyPlan(plan0)
	if err != nil {
		t.Fatalf("initial write error: %v", err)
	}
	// ordered read: KILVM02Reg1 then KILVM02Reg0
	planR := &KILVM02Plan{BaseVersion: s1.Virsion, Reads: []KILVM02Register{KILVM02Reg1, KILVM02Reg0}}
	_, err = s1.ApplyPlan(planR)
	if err != nil {
		t.Fatalf("ordered read error: %v", err)
	}
	// values unchanged
	if v := s1.CurrentValue(KILVM02Reg0); v != 10 {
		t.Fatalf("reg0 expected 10, got %d", v)
	}
	if v := s1.CurrentValue(KILVM02Reg1); v != 20 {
		t.Fatalf("reg1 expected 20, got %d", v)
	}
}

func TestKILVM02DuplicateOperand(t *testing.T) {
	s := NewKILVM02State()
	plan := &KILVM02Plan{BaseVersion: s.Virsion, Reads: []KILVM02Register{KILVM02Reg0}, Writes: map[KILVM02Register]int64{KILVM02Reg0: 5}}
	if _, err := s.ApplyPlan(plan); err == nil {
		t.Fatalf("expected error on duplicate operand, got nil")
	}
}

func TestKILVM02OverwriteConflict(t *testing.T) {
	s := NewKILVM02State()
	plan := &KILVM02Plan{BaseVersion: s.Virsion, Clears: []KILVM02Register{KILVM02Reg0}, Writes: map[KILVM02Register]int64{KILVM02Reg0: 5}}
	if _, err := s.ApplyPlan(plan); err == nil {
		t.Fatalf("expected error on write and clear conflict, got nil")
	}
}

func TestKILVM02DualRegisterConsume(t *testing.T) {
	s := NewKILVM02State()
	plan := &KILVM02Plan{BaseVersion: s.Virsion, Reads: []KILVM02Register{KILVM02Reg0, KILVM02Reg1}}
	if _, err := s.ApplyPlan(plan); err != nil {
		t.Fatalf("dual-register consume failed: %v", err)
	}
}

func TestKILVM02StalePlan(t *testing.T) {
	s := NewKILVM02State()
	plan := &KILVM02Plan{BaseVersion: s.Virsion, Writes: map[KILVM02Register]int64{KILVM02Reg0: 1}}
	s2, err := s.ApplyPlan(plan)
	if err != nil {
		t.Fatalf("apply error: %v", err)
	}
	// use same plan on the new state
	if _, err := s2.ApplyPlan(plan); err == nil {
		t.Fatalf("expected stale plan error, got nil")
	}
	// ensure original state unchanged
	if v := s.CurrentValue(KILVM02Reg0); v != 0 {
		t.Fatalf("original reg0 should remain 0, got %d", v)
	}
}

func TestKILVM02MaxIDOverflow(t *testing.T) {
	max := int64(math.MaxInt64)
	s := &KILVM02State{Virsion: max - 1}
	// first apply should succeed
	plan := &KILVM02Plan{BaseVersion: s.Virsion, Writes: map[KILVM02Register]int64{KILVM02Reg0: 1}}
	s2, err := s.ApplyPlan(plan)
	if err != nil {
		t.Fatalf("apply before overflow error: %v", err)
	}
	// second apply on state with version max should error due overflow
	overflowPlan := &KILVM02Plan{BaseVersion: s2.Virsion, Writes: map[KILVM02Register]int64{KILVM02Reg0: 1}}
	_, err = s2.ApplyPlan(overflowPlan)
	if err == nil {
		t.Fatalf("expected overflow error, got nil")
	}
}

func TestKILVM02CopyIsolation(t *testing.T) {
	s := NewKILVM02State()
	plan := &KILVM02Plan{BaseVersion: s.Virsion, Writes: map[KILVM02Register]int64{KILVM02Reg0: 5}}
	s2, err := s.ApplyPlan(plan)
	if err != nil {
		t.Fatalf("apply error: %v", err)
	}
	// mutate s2
	s2.regs[KILVM02Reg0].Value = 99
	if v := s.CurrentValue(KILVM02Reg0); v != 0 {
		t.Fatalf("original reg0 should remain 0 after mutation, got %d", v)
	}
}

func TestKILVM02DeterministicRetry(t *testing.T) {
	s := NewKILVM02State()
	plan := &KILVM02Plan{BaseVersion: s.Virsion, Writes: map[KILVM02Register]int64{KILVM02Reg0: 7}}
	s1, err := s.ApplyPlan(plan)
	if err != nil {
		t.Fatalf("apply error: %v", err)
	}
	// apply again from s1
	plan2 := &KILVM02Plan{BaseVersion: s1.Virsion, Writes: map[KILVM02Register]int64{KILVM02Reg0: 7}}
	s2, err := s1.ApplyPlan(plan2)
	if err != nil {
		t.Fatalf("second apply error: %v", err)
	}
	if v1 := s1.CurrentValue(KILVM02Reg0); v1 != 7 {
		t.Fatalf("s1 reg0 expected 7, got %d", v1)
	}
	if v2 := s2.CurrentValue(KILVM02Reg0); v2 != 7 {
		t.Fatalf("s2 reg0 expected 7, got %d", v2)
	}
}
