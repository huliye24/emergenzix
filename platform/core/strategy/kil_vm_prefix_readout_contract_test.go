package strategy

import "testing"

func TestKILVM03EmptyPrefix(t *testing.T) {
	vm := NewKILVM03VM()
	if err := vm.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	if err := vm.End(); err == nil {
		t.Error("expected error when ending with empty Reg0")
	}
}

func TestKILVM03BothOccupied(t *testing.T) {
	vm := NewKILVM03VM()
	vm.Start()
	vm.Set0(1)
	vm.Set1(2)
	if err := vm.End(); err == nil {
		t.Error("expected error: Reg1 occupied")
	}
}

func TestKILVM03OnlyReg1(t *testing.T) {
	vm := NewKILVM03VM()
	vm.Start()
	vm.Set1(2)
	if err := vm.End(); err == nil {
		t.Error("expected error: Reg0 empty")
	}
}

func TestKILVM03RepeatedStart(t *testing.T) {
	vm := NewKILVM03VM()
	vm.Start()
	vm.Start() // second start resets
	if err := vm.End(); err == nil {
		t.Error("expected error after repeated Start, no Reg0")
	}
}

func TestKILVM03DuplicateEnd(t *testing.T) {
	vm := NewKILVM03VM()
	vm.Start()
	vm.Set0(10)
	if err := vm.End(); err != nil {
		t.Fatalf("first End failed: %v", err)
	}
	if err := vm.End(); err == nil {
		t.Error("expected duplicate End error")
	}
}

func TestKILVM03TrailingInstruction(t *testing.T) {
	vm := NewKILVM03VM()
	vm.Start()
	vm.Set0(5)
	vm.End()
	if err := vm.Set0(7); err == nil {
		t.Error("expected error modifying after End")
	}
}

func TestKILVM03ReadAfterInvalid(t *testing.T) {
	vm := NewKILVM03VM()
	vm.Start()
	vm.Set0(100)
	// Intentionally call End with mistaken logic: use a wrong reg state.
	// We'll simulate a bad End by calling End twice; second should fail but
	// state remains unchanged.
	vm.End() // first succeeds
	if err := vm.End(); err == nil {
		t.Error("expected duplicate End error")
	}
	// After invalid End, prefix should still be readable.
	reg0, _ := vm.ObservePrefix()
	if reg0 == nil {
		t.Error("expected Reg0 to be defined after error")
	}
}

func TestKILVM03ValidOHLC(t *testing.T) {
	vm := NewKILVM03VM()
	vm.Start()
	ohlc := OHLC{Open: 1.1, High: 2.2, Low: 0.9, Close: 1.9, Volume: 1000}
	if err := vm.Set0(ohlc); err != nil {
		t.Fatalf("Set0 failed: %v", err)
	}
	if err := vm.End(); err != nil {
		t.Fatalf("End failed: %v", err)
	}
}

func TestKILVM03PrefixObservation(t *testing.T) {
	vm := NewKILVM03VM()
	vm.Start()
	vm.Set0(42)
	reg0, unknown := vm.ObservePrefix()
	if reg0 == nil {
		t.Error("expected Reg0 defined in prefix")
	}
	if val, ok := reg0.(int); !ok || val != 42 {
		t.Errorf("Reg0 mismatch: %v %T", reg0, reg0)
	}
	if !unknown {
		t.Error("expected Reg1 unknown flag true")
	}
}
