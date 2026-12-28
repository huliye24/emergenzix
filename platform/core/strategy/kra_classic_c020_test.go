package strategy

import "testing"

func TestT900x330EvaluateTrend(t *testing.T) {
	s, err := T900x330NewKRAClassicC020(1.0, 5)
	if err != nil {
		t.Fatalf("constructor error: %v", err)
	}
	// A strictly increasing series with average change per tick > 1
	prices := []float64{100, 101, 103, 106, 110, 115} // average slope ~3
	state, err := s.Evaluate(prices)
	if err != nil {
		t.Fatalf("evaluate error: %v", err)
	}
	if state != "trend" {
		t.Fatalf("expected trend, got %s", state)
	}
}

func TestT900x330EvaluateMeanReversion(t *testing.T) {
	s, err := T900x330NewKRAClassicC020(5.0, 5)
	if err != nil {
		t.Fatalf("constructor error: %v", err)
	}
	// Flat series – average slope < 5
	prices := []float64{100, 100, 100, 100, 100, 101}
	state, err := s.Evaluate(prices)
	if err != nil {
		t.Fatalf("evaluate error: %v", err)
	}
	if state != "mr" {
		t.Fatalf("expected mr, got %s", state)
	}
}

func TestT900x330InvalidParameters(t *testing.T) {
	if _, err := T900x330NewKRAClassicC020(-1, 5); err == nil {
		t.Fatalf("expected error for negative threshold")
	}
	if _, err := T900x330NewKRAClassicC020(1, 1); err == nil {
		t.Fatalf("expected error for window <= 1")
	}
}

// End of file
