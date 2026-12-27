package strategy

import (
	"math"
	"testing"
)

func TestKILLC02QuadraticLossIdentity(t *testing.T) {
	w := []float64{1, 2}
	C := KILLC02RowWiseIdentity(2)
	r := []float64{1, 2}
	q := 0.0

	loss, err := KILLC02QuadraticLoss(w, C, r, q)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// With weights equal to target and identity C, loss = wᵀw - 2wᵀw + q
	expected := math.Pow(w[0], 2) + math.Pow(w[1], 2) - 2*(w[0]*r[0]+w[1]*r[1]) + q
	if loss != expected {
		t.Errorf("expected loss %v, got %v", expected, loss)
	}
}

func TestKILLC02ResidualSumSquaredIdentity(t *testing.T) {
	w := []float64{2, 3}
	C := KILLC02RowWiseIdentity(2)
	r := []float64{5, 7}

	sumSq, err := KILLC02ResidualSumSquared(w, C, r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Prediction y = C*w = w
	expected := (w[0]-r[0])*(w[0]-r[0]) + (w[1]-r[1])*(w[1]-r[1])
	if sumSq != expected {
		t.Errorf("expected sum squared residual %v, got %v", expected, sumSq)
	}
}

func TestKILLC02DimensionMismatchError(t *testing.T) {
	w := []float64{1, 2, 3}
	C := KILLC02RowWiseIdentity(2) // wrong size
	r := []float64{1, 2, 3}
	_, err := KILLC02QuadraticLoss(w, C, r, 0)
	if err == nil {
		t.Fatalf("expected error due to dimension mismatch, got nil")
	}
}

func TestKILLC02NearZeroCancellation(t *testing.T) {
	// weights and target close but produce small loss
	w := []float64{1e-8, 1e-8}
	C := KILLC02RowWiseIdentity(2)
	r := []float64{1e-8, 1e-8}
	q := 1.0

	loss, err := KILLC02QuadraticLoss(w, C, r, q)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Expected loss roughly -2*(1e-8*1e-8+1e-8*1e-8)+1 = 1 - 2e-16
	expected := 1.0 - 2*math.Pow(1e-8, 2)*2
	if math.Abs(loss-expected) > 1e-12 {
		t.Errorf("expected loss close to %v, got %v", expected, loss)
	}
}
