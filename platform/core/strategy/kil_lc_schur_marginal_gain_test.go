package strategy

import "testing"

func TestKILLC04SchurMarginalGain(t *testing.T) {
	C := []float64{2, 0, 0, 3}
	lam := 1.0
	b := []float64{1, 0}
	r := []float64{0, 1}
	a := 5.0
	s := 10.0
	n := 2
	coeff, loss, err := KILLC04SchurMarginalGain(C, lam, b, r, a, s, n)
	if err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
	if diff := coeff - 2.142857142857143; diff > 1e-6 || diff < -1e-6 {
		t.Errorf("coeff mismatch: %v", coeff)
	}
	if diff := loss - 21.42857142857143; diff > 1e-6 || diff < -1e-6 {
		t.Errorf("loss mismatch: %v", loss)
	}

	// singular matrix
	C = []float64{0, 0, 0, 0}
	lam = 0
	_, _, err = KILLC04SchurMarginalGain(C, lam, b, r, a, s, n)
	if err == nil {
		t.Fatalf("expected error for singular, got none")
	}

	// dimension mismatch
	C = []float64{1, 2, 3, 4, 5}
	_, _, err = KILLC04SchurMarginalGain(C, lam, b, r, a, s, n)
	if err == nil {
		t.Fatalf("expected error for dimension mismatch, got none")
	}
}
