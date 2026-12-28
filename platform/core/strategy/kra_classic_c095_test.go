package strategy

import "testing"

func TestKRAC095ClassicC095_InitialState(t *testing.T) {
	mod := KRAC095NewClassicC095(3)
	if !mod.Active() {
		t.Fatalf("initially should be active")
	}
}

func TestKRAC095ClassicC095_RecordSuccess(t *testing.T) {
	mod := KRAC095NewClassicC095(2)
	mod.RecordResult(false)
	if mod.Active() == false {
		t.Fatalf("after one failure still active")
	}
	mod.RecordResult(true)
	if !mod.Active() {
		t.Fatalf("after success remained active")
	}
}

func TestKRAC095ClassicC095_RecordFailWithinThreshold(t *testing.T) {
	mod := KRAC095NewClassicC095(2)
	mod.RecordResult(false)
	if !mod.Active() {
		t.Fatalf("one failure should not deactivate")
	}
	mod.RecordResult(false)
	if mod.Active() {
		t.Fatalf("deactivated after reaching threshold")
	}
}

func TestKRAC095ClassicC095_RecordFailExceedsThreshold(t *testing.T) {
	mod := KRAC095NewClassicC095(2)
	mod.RecordResult(false)
	mod.RecordResult(false)
	if mod.Active() {
		t.Fatalf("should be inactive after threshold")
	}
	mod.RecordResult(false) // additional failures should keep inactive
	if mod.Active() {
		t.Fatalf("still inactive after further failures")
	}
}

func TestKRAC095ClassicC095_Reset(t *testing.T) {
	mod := KRAC095NewClassicC095(1)
	mod.RecordResult(false)
	if mod.Active() {
		t.Fatalf("inactive after failure")
	}
	mod.Reset()
	if !mod.Active() {
		t.Fatalf("should be active after reset")
	}
	mod.RecordResult(false)
	if mod.Active() {
		t.Fatalf("should become inactive again after failure")
	}
}

func TestKRAC095ClassicC095_NoThreshold(t *testing.T) {
	mod := KRAC095NewClassicC095(0)
	mod.RecordResult(false)
	if !mod.Active() {
		t.Fatalf("should still be active when no threshold")
	}
}
