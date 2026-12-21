package state64

import (
	"testing"
)

// helper to create cutoffs
const cutoff int64 = 1_000_000_000_000

func TestObservedState_Errors(t *testing.T) {
	// test nonbinary bit
	state, _ := ObservedStateFromCode(0, 1, cutoff)
	state.Bits[0] = 2 // invalid bit
	if err := state.ObservedStateValidate(cutoff); err == nil {
		t.Error("expected error for nonbinary bit")
	}

	// test late input
	state, _ = ObservedStateFromCode(1, 1, cutoff)
	state.Inputs[0] = cutoff + 1
	if err := state.ObservedStateValidate(cutoff); err == nil {
		t.Error("expected error for late input")
	}

	// test invalid symbol
	state, _ = ObservedStateFromCode(1, 1, cutoff)
	state.Symbol = "sym$"
	if err := state.ObservedStateValidate(cutoff); err == nil {
		t.Error("expected error for invalid symbol")
	}
}

func TestObservedState_ValidationVariants(t *testing.T) {
	// exhaustive 64 codes, two directions each
	dirs := []int{-1, 0, 1}
	for code := 0; code < 64; code++ {
		for _, d := range dirs {
			st, err := ObservedStateFromCode(code, d, cutoff)
			if err != nil {
				t.Fatalf("unexpected construction error code %d: %v", code, err)
			}
			if err := st.ObservedStateValidate(cutoff); err != nil {
				t.Errorf("valid state failed: code %d dir %d err %v", code, d, err)
			}
			// side check: bits->code roundtrip
			c, err := st.ObservedStateBitsToCode()
			if err != nil {
				t.Errorf("bits to code error: %v", err)
			}
			if c != code {
				t.Errorf("code mismatch roundtrip: %d vs %d", code, c)
			}
		}
	}
}
