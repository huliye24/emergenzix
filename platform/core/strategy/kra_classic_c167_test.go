package strategy

import "testing"

func TestKRAClassicC167_Evaluate(t *testing.T) {
	tests := []struct {
		core     float64
		research float64
		wantOk   bool
		msg      string
	}{
		{100, 50, true, "within bounds"},
		{100, 150, false, "research exceeds core"},
		{-10, 10, false, "negative core"},
		{10, -5, false, "negative research"},
	}
	for _, tt := range tests {
		k := NewKRAClassicC167(tt.core, tt.research)
		got := k.Evaluate()
		if got != tt.wantOk {
			t.Fatalf("core=%.2f research=%.2f: expected %v, got %v (%s)", tt.core, tt.research, tt.wantOk, got, tt.msg)
		}
	}
}

func TestKRAClassicC167_NextPlan(t *testing.T) {
	k := NewKRAClassicC167(100, 40)
	plan := k.NextPlan()
	if plan != "plan for research capital 40.00" {
		t.Fatalf("expected plan string for 40, got %q", plan)
	}
	k.ResearchCapital = -1
	if p := k.NextPlan(); p != "rejection" {
		t.Fatalf("expected rejection string, got %q", p)
	}
}

// End of file
