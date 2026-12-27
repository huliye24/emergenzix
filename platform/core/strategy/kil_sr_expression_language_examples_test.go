package strategy

import "testing"

func TestKILSR05EncodeBasicShift(t *testing.T) {
	// KILSR05Example: BEGIN, const5, Add, END
	tokens := []int{KILSR05Begin, KILSR05ConstantBase + 5, KILSR05Add, KILSR05End}
	maxLen := 5
	ex, err := KILSR05EncodeExpression(tokens, maxLen)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedInput := []int{KILSR05Begin, KILSR05ConstantBase + 5, KILSR05Add, KILSR05Pad, KILSR05Pad}
	if !kilsr05SliceEqual(ex.Input, expectedInput) {
		t.Fatalf("input mismatch: got %v, want %v", ex.Input, expectedInput)
	}
	expectedTarget := []int{KILSR05ConstantBase + 5, KILSR05Add, KILSR05End, KILSR05Pad, KILSR05Pad}
	if !kilsr05SliceEqual(ex.Target, expectedTarget) {
		t.Fatalf("target mismatch: got %v, want %v", ex.Target, expectedTarget)
	}
	expectedMask := []bool{true, true, true, false, false}
	if !kilsr05BoolSliceEqual(ex.ValidMask, expectedMask) {
		t.Fatalf("mask mismatch: got %v, want %v", ex.ValidMask, expectedMask)
	}
}

func TestKILSR05EncodeMissingEnd(t *testing.T) {
	tokens := []int{KILSR05Begin, KILSR05Add}
	_, err := KILSR05EncodeExpression(tokens, 4)
	if err == nil {
		t.Fatal("expected error for missing EOS")
	}
}

func TestKILSR05EncodePaddingTruncation(t *testing.T) {
	// 6 tokens long -> after shift, input length 5, but maxLen 3
	tokens := []int{KILSR05Begin, KILSR05ConstantBase + 1, KILSR05Add, KILSR05Sub, KILSR05Mul, KILSR05End}
	maxLen := 3
	ex, err := KILSR05EncodeExpression(tokens, maxLen)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ex.Input) != 3 || len(ex.Target) != 3 {
		t.Fatalf("expected sequences of length 3, got %d and %d", len(ex.Input), len(ex.Target))
	}
	// Input should be first 3 tokens: BEGIN, const1, Add
	expectedInput := []int{KILSR05Begin, KILSR05ConstantBase + 1, KILSR05Add}
	if !kilsr05SliceEqual(ex.Input, expectedInput) {
		t.Fatalf("input mismatch after truncation: got %v, want %v", ex.Input, expectedInput)
	}
	// Target should be shift: const1, Add, Sub
	expectedTarget := []int{KILSR05ConstantBase + 1, KILSR05Add, KILSR05Sub}
	if !kilsr05SliceEqual(ex.Target, expectedTarget) {
		t.Fatalf("target mismatch after truncation: got %v, want %v", ex.Target, expectedTarget)
	}
}

// Helper functions for slice comparison.
func kilsr05SliceEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func kilsr05BoolSliceEqual(a, b []bool) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
