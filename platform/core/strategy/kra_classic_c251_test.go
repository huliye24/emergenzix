package strategy

import "testing"

// TestOverfitted flags an over‑fit scenario as expected.
func TestOverfitted(t *testing.T) {
	// Training data: perfect linear with slope 2.
	trainX := []float64{0, 1, 2, 3}
	trainY := []float64{0, 2, 4, 6}

	// Validation data: same x but different intercept.
	valX := []float64{0, 1, 2, 3}
	valY := []float64{5, 7, 9, 11}

	var s C251Strategy
	s.Train(trainX, trainY)
	if s.Overfitted(valX, valY) == false {
		t.Fatalf("expected overfitted to be true, got false")
	}
}

// TestNotOverfitted ensures that a model with acceptable validation error
// does not trigger the over‑fit flag.  It is not part of the original brief
// but helps guard against accidental future changes.
func TestNotOverfitted(t *testing.T) {
	trainX := []float64{0, 1, 2, 3}
	trainY := []float64{0, 2, 4, 6}

	// Validation with same function, so error should be zero.
	valX := []float64{0, 1, 2, 3}
	valY := []float64{0, 2, 4, 6}

	var s C251Strategy
	s.Train(trainX, trainY)
	if s.Overfitted(valX, valY) == true {
		t.Fatalf("expected overfitted to be false, got true")
	}
}
