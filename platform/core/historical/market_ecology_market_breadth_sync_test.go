package historical

import "testing"

func TestME28AllUp(t *testing.T) {
	snap := []float64{5, 6, 7}
	m, err := ME28MarketBreadthSync(snap, 1, -100)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Up != 3 || m.Down != 0 || m.Zero != 0 || m.ExtremeDown != 0 {
		t.Fatalf("unexpected counts: %+v", m)
	}
	if m.PercentUp != 1 || m.PercentDown != 0 || m.PercentZero != 0 {
		t.Fatalf("unexpected percentages: %+v", m)
	}
}

func TestME28Mixed(t *testing.T) {
	snap := []float64{-5, -2, 0.5, 4}
	m, err := ME28MarketBreadthSync(snap, 1, -3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Up != 1 || m.Down != 2 || m.Zero != 1 || m.ExtremeDown != 1 {
		t.Fatalf("unexpected counts: %+v", m)
	}
	if m.PercentUp != 0.25 || m.PercentDown != 0.5 || m.PercentZero != 0.25 {
		t.Fatalf("unexpected percentages: %+v", m)
	}
}

func TestME28ThresholdEquality(t *testing.T) {
	snap := []float64{1, -1, 0}
	m, err := ME28MarketBreadthSync(snap, 1, -5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Up != 0 || m.Down != 0 || m.Zero != 3 || m.ExtremeDown != 0 {
		t.Fatalf("unexpected counts: %+v", m)
	}
	if m.PercentZero != 1 || m.PercentUp != 0 || m.PercentDown != 0 {
		t.Fatalf("unexpected percentages: %+v", m)
	}
}

func TestME28EmptyError(t *testing.T) {
	_, err := ME28MarketBreadthSync([]float64{}, 1, -1)
	if err == nil {
		t.Fatalf("expected error for empty input")
	}
}
