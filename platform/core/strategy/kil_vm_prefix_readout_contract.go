package strategy

import "fmt"

// KILVM03VM implements a minimal two‑register virtual machine used in
// the KIL‑VM contract. The VM follows the rules required by the T900.918
// issue: two frozen registers (Reg0, Reg1) that are reset on Start, can be
// written to before End, and must satisfy strict conditions upon End.
//
// Prefix observation is read‑only and does not consume or mutate the VM
// state.
//
// The implementation intentionally uses only the Go standard library and
// keeps all logic deterministic.

type KILVM03VM struct {
	reg0    interface{}
	reg1    interface{}
	started bool
	ended   bool
}

// NewKILVM03VM creates a fresh instance.
func NewKILVM03VM() *KILVM03VM { return &KILVM03VM{} }

// Start resets the VM to a clean state. Repeated calls are allowed and
// simply re‑initialise the registers.
func (v *KILVM03VM) Start() error {
	v.started = true
	v.ended = false
	v.reg0 = nil
	v.reg1 = nil
	return nil
}

// Set0 writes a value to Reg0. Allowed only before End.
func (v *KILVM03VM) Set0(val interface{}) error {
	if !v.started {
		return fmt.Errorf("vm not started")
	}
	if v.ended {
		return fmt.Errorf("cannot modify after End")
	}
	v.reg0 = val
	return nil
}

// Set1 writes a value to Reg1. Allowed only before End.
func (v *KILVM03VM) Set1(val interface{}) error {
	if !v.started {
		return fmt.Errorf("vm not started")
	}
	if v.ended {
		return fmt.Errorf("cannot modify after End")
	}
	v.reg1 = val
	return nil
}

// End finalises the program. It succeeds only when Reg0 is defined, Reg1
// is empty, and no further instructions are pending.
func (v *KILVM03VM) End() error {
	if !v.started {
		return fmt.Errorf("vm not started")
	}
	if v.ended {
		return fmt.Errorf("duplicate End")
	}
	if v.reg0 == nil {
		return fmt.Errorf("Reg0 empty")
	}
	if v.reg1 != nil {
		return fmt.Errorf("Reg1 occupied")
	}
	v.ended = true
	return nil
}

// ObservePrefix returns a read‑only snapshot of the current registers.
// Reg1 is always reported as unknown.
func (v *KILVM03VM) ObservePrefix() (reg0 interface{}, reg1Unknown bool) {
	reg0 = v.reg0
	reg1Unknown = true
	return
}

// OHLC represents a lightweight candle used by the test fixture.
// It contains only the fields needed for the unit tests.

type OHLC struct {
	Open, High, Low, Close, Volume float64
}
