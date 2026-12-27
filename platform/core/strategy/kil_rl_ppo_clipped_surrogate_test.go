package strategy

import (
	"math"
	"testing"
)

func kilrl17ApproxEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestKILRL17ClippedSurrogateObjective(t *testing.T) {
	eps := 0.2
	tests := []struct {
		name      string
		logNew    float64
		logOld    float64
		adv       float64
		wantObj   float64
		wantDeriv float64
		expectErr bool
	}{
		{"PositiveWithin", math.Log(1.05), math.Log(1.0), 1.0, 1.05, 1.05, false},
		{"PositiveAboveClip", math.Log(1.65), math.Log(1.0), 1.0, 1.2, 0.0, false},
		{"PositiveBelowClip", math.Log(0.6), math.Log(1.0), 1.0, 0.6, 0.6, false},
		{"NegativeAboveClip", math.Log(1.65), math.Log(1.0), -2.0, -3.3, -3.3, false},
		{"NegativeBelowClip", math.Log(0.6), math.Log(1.0), -2.0, -1.6, 0.0, false},
		{"BoundaryEqualityPositive", math.Log(1.2), math.Log(1.0), 1.0, 1.2, 0.0, false},
		{"BoundaryEqualityNegative", math.Log(1.2), math.Log(1.0), -1.0, -1.2, 0.0, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			obj, err := KILRL17ClippedSurrogateObjective(tc.logNew, tc.logOld, tc.adv, eps)
			if tc.expectErr {
				if err == nil {
					t.Fatalf("expected error but got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !kilrl17ApproxEqual(obj, tc.wantObj, 1e-4) {
				t.Fatalf("objective mismatch: got %v want %v", obj, tc.wantObj)
			}
			deriv, err := KILRL17ClippedSurrogateDerivative(tc.logNew, tc.logOld, tc.adv, eps)
			if err != nil {
				t.Fatalf("derivative error: %v", err)
			}
			if !kilrl17ApproxEqual(deriv, tc.wantDeriv, 1e-4) {
				t.Fatalf("derivative mismatch: got %v want %v", deriv, tc.wantDeriv)
			}
		})
	}
}

func TestKILRL17ClippedSurrogateErrorHandling(t *testing.T) {
	// Invalid epsilon
	if _, err := KILRL17ClippedSurrogateObjective(0, 0, 1, 0); err == nil {
		t.Fatalf("expected error for epsilon=0")
	}
	// Nonfinite log
	if _, err := KILRL17ClippedSurrogateObjective(math.Inf(1), 0, 1, 0.2); err == nil {
		t.Fatalf("expected error for nonfinite logNew")
	}
	// Overflow diff
	if _, err := KILRL17ClippedSurrogateObjective(1000, 0, 1, 0.2); err == nil {
		t.Fatalf("expected overflow error")
	}
	if _, err := KILRL17ClippedSurrogateDerivative(math.Inf(-1), 0, 1, 0.2); err == nil {
		t.Fatalf("expected error for negative overflow")
	}
}
