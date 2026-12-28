package historical

import (
	"math"
	"testing"
)

func TestPinballLossScalar(t *testing.T) {
	loss, err := PinballLossScalar(1, 1, 0.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if loss != 0 {
		t.Fatalf("expected loss 0, got %v", loss)
	}
}

func TestPinballLossUnderestimation(t *testing.T) {
	loss, err := PinballLossScalar(2, 1, 0.25)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	expected := 0.25
	if math.Abs(loss-expected) > 1e-9 {
		t.Fatalf("expected %v, got %v", expected, loss)
	}
}

func TestPinballLossOverestimation(t *testing.T) {
	loss, err := PinballLossScalar(1, 2, 0.25)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	expected := 0.75
	if math.Abs(loss-expected) > 1e-9 {
		t.Fatalf("expected %v, got %v", expected, loss)
	}
}

func TestPinballLossVector(t *testing.T) {
	yTrue := []float64{1, 3}
	yPred := []float64{2, 2}
	loss, err := PinballLoss(yTrue, yPred, 0.5)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	expected := 0.5
	if math.Abs(loss-expected) > 1e-9 {
		t.Fatalf("expected %v, got %v", expected, loss)
	}
}

func TestPinballLossNonFinite(t *testing.T) {
	_, err := PinballLossScalar(math.NaN(), 1, 0.5)
	if err == nil {
		t.Fatalf("expected error for NaN yTrue")
	}
	_, err = PinballLossScalar(1, math.Inf(1), 0.5)
	if err == nil {
		t.Fatalf("expected error for Inf yPred")
	}
}

func TestPinballLossLengthMismatch(t *testing.T) {
	_, err := PinballLoss([]float64{1, 2}, []float64{1}, 0.5)
	if err == nil {
		t.Fatalf("expected error for length mismatch")
	}
}

func TestPinballLossAlphaBounds(t *testing.T) {
	_, err := PinballLossScalar(1, 1, 0)
	if err == nil {
		t.Fatalf("expected error for alpha=0")
	}
	_, err = PinballLossScalar(1, 1, 1)
	if err == nil {
		t.Fatalf("expected error for alpha=1")
	}
}

// Regression: invalid inputs never become a valid zero/NaN score.
func TestPinballLossSprintInvalid(t *testing.T) {
	cases := []struct {
		a, b []float64
		q    float64
	}{
		{nil, nil, .5}, {[]float64{1}, []float64{1}, math.NaN()},
		{[]float64{math.MaxFloat64}, []float64{-math.MaxFloat64}, .75},
	}
	for _, c := range cases {
		if s, e := PinballLoss(c.a, c.b, c.q); e == nil {
			t.Errorf("invalid accepted: score=%v", s)
		}
	}
}
func TestPinballLossSprintLargeMean(t *testing.T) {
	a := []float64{math.MaxFloat64, math.MaxFloat64, math.MaxFloat64}
	b := []float64{0, 0, 0}
	if g, e := PinballLoss(a, b, .5); e != nil || g != math.MaxFloat64*.5 {
		t.Fatalf("mean=%g err=%v", g, e)
	}
	if a[0] != math.MaxFloat64 || b[0] != 0 {
		t.Fatal("mutated")
	}
}

func TestPinballLossSprintReference(t *testing.T) {
	for k := 0; k < 256; k++ {
		a, b := make([]float64, 9), make([]float64, 9)
		q := float64(k%7+1) / 8
		var want float64
		for i := range a {
			a[i] = float64((k*(i+3)+i*i)%13 - 6)
			b[i] = float64((k+i*3)%9 - 4)
			u := a[i] - b[i]
			want += math.Max(q*u, (q-1)*u)
		}
		r, e := PinballLossSummary(a, b, q)
		if e != nil || math.Abs(r.Mean-want/9) > 1e-12 || r.ExpectedPairs != 9 || r.ValidPairs != 9 || r.Denominator != 9 || r.Unit != "input_value" {
			t.Fatalf("%+v %v want=%g", r, e, want/9)
		}
	}
	if _, e := PinballLossScalar(math.SmallestNonzeroFloat64, 0, .25); e == nil {
		t.Fatal("underflow concealed")
	}
}
