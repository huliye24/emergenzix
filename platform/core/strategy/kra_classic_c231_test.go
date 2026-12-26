package strategy

import "testing"

func TestClassicC231Evaluate(t *testing.T) {
	strat := NewClassicC231()
	result := strat.Evaluate()
	if result != "placeholder" {
		t.Fatalf("expected placeholder, got %s", result)
	}
}

func TestClassicC231Version(t *testing.T) {
	strat := NewClassicC231()
	ver := strat.Version()
	if ver != "C231-1.0" {
		t.Fatalf("expected version C231-1.0, got %s", ver)
	}
}
