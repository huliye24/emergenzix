package strategy

import "testing"

func TestKRAClassicC285_Evaluate(t *testing.T) {
	cases := []struct {
		profit    float64
		costRate  float64
		threshold float64
		wanted    bool
		txt       string
	}{
		{12000, 0.05, 11000, true, "high profit, low fee"},
		{10000, 0.05, 11000, false, "net below threshold"},
		{-5000, 0.02, 0, false, "negative gross profit"},
		{1000, 0, 0, true, "zero fee, zero threshold"},
		{500, 1.0, 0, false, "full deduction, net zero"},
	}
	for _, c := range cases {
		d := NewKRAClassicC285(c.profit, c.costRate, c.threshold)
		got := d.Evaluate()
		if got != c.wanted {
			t.Fatalf("case %s: expected %v, got %v", c.txt, c.wanted, got)
		}
	}
}

func TestKRAClassicC285_NextPlan(t *testing.T) {
	c := NewKRAClassicC285(12000, 0.05, 11000)
	plan := c.NextPlan()
	if plan != "Trade net=11400.00" {
		t.Fatalf("expected trade plan, got %q", plan)
	}
	c = NewKRAClassicC285(10000, 0.05, 11000)
	plan = c.NextPlan()
	if plan != "Hold" {
		t.Fatalf("expected hold plan, got %q", plan)
	}
}

func TestKRAClassicC285_Reason(t *testing.T) {
	c := NewKRAClassicC285(100, 0, 0)
	if c.ReasonForRejection() != "unknown rejection" {
		t.Fatalf("expected unknown rejection when net above threshold")
	}
	c = NewKRAClassicC285(-100, 0.01, 0)
	if c.ReasonForRejection() != "non‑positive expected profit" {
		t.Fatalf("expected non‑positive message, got %q", c.ReasonForRejection())
	}
}

// End of file
