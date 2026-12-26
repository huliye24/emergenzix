package strategy

import (
	"math"
	"testing"
)

func TestQuadraticLossGradientBasic(t *testing.T) {
	C := [][]float64{{2, 0}, {0, 3}}
	w := []float64{1, 2}
	r := []float64{0.5, 0.5}
	lambda := 0.0
	q := 4.0

	loss, grad, err := QuadraticLossGradient(w, C, r, lambda, q)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Expected loss = 14 - 3 + 4 = 15
	if math.Abs(loss-15) > 1e-9 {
		t.Fatalf("loss mismatch: got %v, want 15", loss)
	}
	if len(grad) != 2 {
		t.Fatalf("gradient length %d", len(grad))
	}
	expectedGrad := []float64{3, 11}
	for i, v := range expectedGrad {
		if math.Abs(grad[i]-v) > 1e-9 {
			t.Fatalf("grad[%d] mismatch: got %v, want %v", i, grad[i], v)
		}
	}
}

func TestQuadraticLossGradientLambda(t *testing.T) {
	C := [][]float64{{2, 0}, {0, 3}}
	w := []float64{1, 2}
	r := []float64{0.5, 0.5}
	lambda := 1.0
	q := 4.0

	loss, grad, err := QuadraticLossGradient(w, C, r, lambda, q)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// loss: 14 - 3 + 5 + 4 = 20
	if math.Abs(loss-20) > 1e-9 {
		t.Fatalf("loss mismatch: got %v, want 20", loss)
	}
	expectedGrad := []float64{5, 15}
	for i, v := range expectedGrad {
		if math.Abs(grad[i]-v) > 1e-9 {
			t.Fatalf("grad[%d] mismatch: got %v, want %v", i, grad[i], v)
		}
	}
}

func TestNumericalGradient(t *testing.T) {
	n := 3
	C := [][]float64{{1, 0.5, 0}, {0.5, 2, 0.3}, {0, 0.3, 1.5}}
	w := []float64{0.2, -0.4, 0.6}
	r := []float64{0.1, 0.2, -0.1}
	lambda := 0.7
	q := 2.0

	_, grad, err := QuadraticLossGradient(w, C, r, lambda, q)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	eps := 1e-6
	for i := 0; i < n; i++ {
		wPlus := make([]float64, n)
		wMinus := make([]float64, n)
		copy(wPlus, w)
		copy(wMinus, w)
		wPlus[i] += eps
		wMinus[i] -= eps
		lossPlus, _, err1 := QuadraticLossGradient(wPlus, C, r, lambda, q)
		if err1 != nil {
			t.Fatalf("error in wPlus: %v", err1)
		}
		lossMinus, _, err2 := QuadraticLossGradient(wMinus, C, r, lambda, q)
		if err2 != nil {
			t.Fatalf("error in wMinus: %v", err2)
		}
		numGrad := (lossPlus - lossMinus) / (2 * eps)
		if math.Abs(numGrad-grad[i]) > 1e-6 {
			t.Fatalf("numerical grad mismatch at %d: got %v, analytic %v", i, numGrad, grad[i])
		}
	}
}

func TestErrors(t *testing.T) {
	C := [][]float64{{1, 0}, {0, 1}}
	w := []float64{1, 2}
	r := []float64{0.5}
	_, _, err := QuadraticLossGradient(w, C, r, 0, 0)
	if err == nil {
		t.Fatalf("expected dimension mismatch error")
	}
	_, _, err = QuadraticLossGradient(w, C, w, -1, 0)
	if err == nil {
		t.Fatalf("expected negative lambda error")
	}
	Csym := [][]float64{{1, 2}, {3, 1}}
	_, _, err = QuadraticLossGradient(w, Csym, w, 0, 0)
	if err == nil {
		t.Fatalf("expected non‑symmetric matrix error")
	}
	_, _, err = QuadraticLossGradient(nil, C, w, 0, 0)
	if err == nil {
		t.Fatalf("expected empty weight vector error")
	}
}
