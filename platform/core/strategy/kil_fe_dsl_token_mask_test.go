package strategy

import "testing"

func TestMaskEmptyStack(t *testing.T) {
	state := DSLState{Stack: []ValueType{}, RemainingTokens: 3, RemainingBudget: 10.0}
	mask := NextTokenMask(state)
	expected := []TokenID{TokenPushInt, TokenPushMoney}
	if !equalTokenSlices(mask, expected) {
		t.Fatalf("expected mask %v, got %v", expected, mask)
	}
}

func TestMaskUnderfilledStack(t *testing.T) {
	state := DSLState{Stack: []ValueType{ValueInt}, RemainingTokens: 3, RemainingBudget: 10.0}
	mask := NextTokenMask(state)
	// Binary operators require two ints, so none allowed.
	if containsToken(mask, TokenAdd) || containsToken(mask, TokenSub) || containsToken(mask, TokenMul) || containsToken(mask, TokenDiv) {
		t.Fatalf("binary operators should not be allowed: %v", mask)
	}
	// END not allowed because we are not at final token position.
	if containsToken(mask, TokenEnd) {
		t.Fatalf("END should not be allowed when remaining tokens >1: %v", mask)
	}
	// Push tokens should be allowed.
	if !(containsToken(mask, TokenPushInt) && containsToken(mask, TokenPushMoney)) {
		t.Fatalf("push tokens should be allowed: %v", mask)
	}
}

func TestMaskWrongUnit(t *testing.T) {
	state := DSLState{Stack: []ValueType{ValueMoney}, RemainingTokens: 3, RemainingBudget: 10.0}
	mask := NextTokenMask(state)
	// No binary operators because stack top is Money.
	if len(opSpecs) != 4 {
		t.Fatal("opSpecs not initialized correctly")
	}
	for op := range opSpecs {
		if containsToken(mask, op) {
			t.Fatalf("operator %v should not be allowed on Money stack", op)
		}
	}
	// Push tokens allowed.
	if !(containsToken(mask, TokenPushInt) && containsToken(mask, TokenPushMoney)) {
		t.Fatalf("push tokens should be allowed: %v", mask)
	}
}

func TestMaskCorrectEnd(t *testing.T) {
	state := DSLState{Stack: []ValueType{ValueInt}, RemainingTokens: 1, RemainingBudget: 10.0}
	mask := NextTokenMask(state)
	// END should be allowed.
	if !containsToken(mask, TokenEnd) {
		t.Fatalf("END should be allowed when remaining tokens == 1 and stack size == 1: %v", mask)
	}
	// Binary operators not allowed because need two ints.
	if containsToken(mask, TokenAdd) || containsToken(mask, TokenSub) || containsToken(mask, TokenMul) || containsToken(mask, TokenDiv) {
		t.Fatalf("binary operators should not be allowed when only one token left: %v", mask)
	}
}

// Helper to check if slice contains a TokenID.
func containsToken(s []TokenID, t TokenID) bool {
	for _, v := range s {
		if v == t {
			return true
		}
	}
	return false
}

// Helper to compare two token slices regardless of order.
func equalTokenSlices(a, b []TokenID) bool {
	if len(a) != len(b) {
		return false
	}
	for _, x := range a {
		if !containsToken(b, x) {
			return false
		}
	}
	return true
}
