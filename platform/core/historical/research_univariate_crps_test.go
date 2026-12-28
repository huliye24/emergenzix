package historical

import (
	"math"
	"testing"
)

// helper to compare floats with tolerance.
func crpsArchiveApproxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestCRPSConstantPrediction(t *testing.T) {
	pred := []float64{5, 5, 5}
	obs := 5.0
	score, err := CRPS(pred, obs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !crpsArchiveApproxEqual(score, 0, 1e-12) {
		t.Fatalf("expected 0, got %f", score)
	}

	obs2 := 7.0
	score2, err := CRPS(pred, obs2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !crpsArchiveApproxEqual(score2, 2, 1e-12) {
		t.Fatalf("expected 2, got %f", score2)
	}
}

func TestCRPSTwoSamples(t *testing.T) {
	pred := []float64{5, 7}
	obs := 6.0
	score, err := CRPS(pred, obs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !crpsArchiveApproxEqual(score, 0.5, 1e-12) {
		t.Fatalf("expected 0.5, got %f", score)
	}
}

func TestCRPSInvalidInput(t *testing.T) {
	_, err := CRPS(nil, 1)
	if err == nil {
		t.Fatal("expected error for empty samples")
	}
	_, err = CRPS([]float64{1, 2}, math.NaN())
	if err == nil {
		t.Fatal("expected error for NaN observation")
	}
	_, err = CRPS([]float64{1, math.Inf(1)}, 0)
	if err == nil {
		t.Fatal("expected error for infinite sample")
	}
}

func TestCRPSDynamics(t *testing.T) {
	// Randomly generated values cannot be verified exactly; we just ensure non‑negative.
	pred := []float64{-3, 0, 2, 10}
	obs := 1.5
	score, err := CRPS(pred, obs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if score < 0 {
		t.Fatalf("CRPS must be non‑negative, got %f", score)
	}
}

// Brute-force independent pairwise definition on integer grids.
func TestCRPSSprintReference(t *testing.T) {
	for n := 1; n <= 8; n++ {
		for k := 0; k < 256; k++ {
			x := make([]float64, n)
			for i := range x {
				x[i] = float64((k*(i+3)+i*i)%13 - 6)
			}
			y := float64(k%7 - 3)
			var a, b float64
			for _, u := range x {
				a += math.Abs(u - y)
				for _, v := range x {
					b += math.Abs(u - v)
				}
			}
			want := a/float64(n) - b/(2*float64(n*n))
			before := append([]float64(nil), x...)
			got, e := CRPS(x, y)
			if e != nil || math.Abs(got-want) > 1e-12 {
				t.Fatalf("x=%v y=%g got=%g want=%g err=%v", x, y, got, want, e)
			}
			for i := range x {
				if x[i] != before[i] {
					t.Fatal("mutated")
				}
			}
		}
	}
}
func TestCRPSSprintExtreme(t *testing.T) {
	m := math.MaxFloat64
	if g, e := CRPS([]float64{m, m, m}, m); e != nil || g != 0 {
		t.Fatalf("constant max: %g %v", g, e)
	}
	if g, e := CRPS([]float64{-m, m}, 0); e != nil || g != m/2 {
		t.Fatalf("symmetric max: %g %v", g, e)
	}
	if _, e := CRPS([]float64{m}, -m); e == nil {
		t.Fatal("accepted overflow")
	}
}

func TestCRPSSprintSummary(t *testing.T) {
	r, e := CRPSSummary([]float64{1, 1, 3}, 2)
	if e != nil || math.Abs(r.Score-5.0/9.0) > 1e-12 || r.SampleCount != 3 || r.ValidSamples != 3 || r.CDFDenominatorRoot != 3 || r.Unit != "input_value" {
		t.Fatalf("%+v %v", r, e)
	}
	if _, e := CRPS([]float64{0, math.SmallestNonzeroFloat64}, 0); e == nil {
		t.Fatal("underflow concealed")
	}
}
