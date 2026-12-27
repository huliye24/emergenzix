package strategy

import (
	"math"
	"math/rand"
	"testing"
)

// objective computes the correlation objective value: (wᵀ r) / sqrt(wᵀ C w)
func KILCG04objective(w, r []float64, C [][]float64) float64 {
	n := len(w)
	q := 0.0
	wTr := 0.0
	for i := 0; i < n; i++ {
		sum := 0.0
		for j := 0; j < n; j++ {
			sum += C[i][j] * w[j]
		}
		q += w[i] * sum
		wTr += w[i] * r[i]
	}
	return wTr / math.Sqrt(q)
}

// finiteDiff computes the numerical gradient via centered difference
func KILCG04finiteDiff(w, r []float64, C [][]float64, idx int, eps float64) float64 {
	wPlus := make([]float64, len(w))
	wMinus := make([]float64, len(w))
	copy(wPlus, w)
	copy(wMinus, w)
	wPlus[idx] += eps
	wMinus[idx] -= eps
	fPlus := KILCG04objective(wPlus, r, C)
	fMinus := KILCG04objective(wMinus, r, C)
	return (fPlus - fMinus) / (2 * eps)
}

func TestKILCG04KilCG04ICGradientBasic(t *testing.T) {
	// deterministic random data
	seed := int64(12345)
	rand.Seed(seed)

	n := 4
	w := make([]float64, n)
	r := make([]float64, n)
	A := make([][]float64, n)
	for i := range w {
		w[i] = rand.NormFloat64()
		r[i] = rand.NormFloat64()
		A[i] = make([]float64, n)
	}
	for i := 0; i < n; i++ {
		for j := 0; j <= i; j++ {
			val := rand.NormFloat64()
			A[i][j] = val
			A[j][i] = val
		}
	}
	// Build symmetric PSD matrix C = A * Aᵀ
	C := make([][]float64, n)
	for i := 0; i < n; i++ {
		C[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			sum := 0.0
			for k := 0; k < n; k++ {
				sum += A[i][k] * A[j][k]
			}
			C[i][j] = sum
		}
	}

	grad, err := KILCG04KilCG04ICGradient(w, r, C)
	if err != nil {
		t.Fatalf("gradient returned error: %v", err)
	}

	// Verify gradient matches finite differences within tolerance
	const eps = 1e-6
	const relTol = 1e-5
	for i := 0; i < n; i++ {
		num := KILCG04finiteDiff(w, r, C, i, eps)
		dat := grad[i]
		if math.Abs(num-dat) > relTol*math.Abs(dat) {
			t.Errorf("index %d: analytic %#v differs from numeric %#v", i, dat, num)
		}
	}

	// Check orthogonality: w ⋅ grad ≈ 0
	dot := 0.0
	for i := 0; i < n; i++ {
		dot += w[i] * grad[i]
	}
	if math.Abs(dot) > 1e-5 {
		t.Errorf("w·grad not zero: %g", dot)
	}
}

func TestKILCG04KilCG04ICGradientZeroQ(t *testing.T) {
	// zero vector leads to q==0
	w := []float64{0, 0, 0}
	r := []float64{1, -1, 2}
	C := [][]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	_, err := KILCG04KilCG04ICGradient(w, r, C)
	if err == nil {
		t.Fatal("expected error for zero q; got nil")
	}
}

func TestKILCG04KilCG04ICGradientInvalidSizes(t *testing.T) {
	w := []float64{1, 2}
	r := []float64{3, 4, 5}
	C := [][]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	_, err := KILCG04KilCG04ICGradient(w, r, C)
	if err == nil {
		t.Fatalf("expected error for mismatched r length; got nil")
	}

	w = []float64{1, 2, 3}
	C2 := [][]float64{{1, 0}, {0, 1}}
	_, err = KILCG04KilCG04ICGradient(w, r, C2)
	if err == nil {
		t.Fatalf("expected error for mismatched C size; got nil")
	}
}

func TestKILCG04KilCG04ICGradientNaN(t *testing.T) {
	w := []float64{math.NaN()}
	r := []float64{1}
	C := [][]float64{{1}}
	_, err := KILCG04KilCG04ICGradient(w, r, C)
	if err == nil {
		t.Fatal("expected error for NaN input; got nil")
	}
}
