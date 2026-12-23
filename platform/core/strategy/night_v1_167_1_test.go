package strategy

import "testing"

func TestNight167C1Budget_Evaluate(t *testing.T) {
	tests := []struct {
		amount float64
		max    float64
		wantOk bool
		msg    string
	}{
		{10, 100, true, "within bounds"},
		{200, 100, false, "exceeds max"},
		{-5, 100, false, "negative"},
	}
	for _, tt := range tests {
		b := NewNight167C1Budget(tt.amount, tt.max)
		got := b.Evaluate()
		if got != tt.wantOk {
			t.Fatalf("amount=%.2f max=%.2f: expected %v, got %v (%s)", tt.amount, tt.max, tt.wantOk, got, tt.msg)
		}
	}
}

func TestNight167C1Budget_NextPlan(t *testing.T) {
	b := NewNight167C1Budget(42)
	plan := b.NextPlan()
	if plan != "plan for 42.00" {
		t.Fatalf("expected plan string for 42, got %q", plan)
	}
	b.Amount = -1
	if p := b.NextPlan(); p != "budget invalid" {
		t.Fatalf("expected rejection string, got %q", p)
	}
}

// End of file
