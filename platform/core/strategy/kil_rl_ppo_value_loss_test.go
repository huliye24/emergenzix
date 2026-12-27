package strategy

import (
	"math"
	"testing"
)

func kilrl18ApproxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestKILRL18ValueLoss(t *testing.T) {
	cases := []struct {
		name     string
		target   float64
		oldValue float64
		newValue float64
		clip     float64
		wantLoss float64
		wantGrad float64
		wantErr  bool
	}{
		{"unclipped", 1, 0, 5, 1, 8, 4, false},
		{"clipped inside", 5, 0, 0.8, 1, 8.82, -4.2, false},
		{"clipped outside", 5, 0, 5, 1, 8, 0, false},
		{"old equal new", 3, 2, 2, 1, 0.5, -1, false},
		{"negative clip", 1, 0, 2, -1, 0, 0, true},
		{"nan input", math.NaN(), 0, 1, 1, 0, 0, true},
	}

	for _, tc := range cases {
		loss, grad, err := KILRL18ValueLoss(tc.target, tc.oldValue, tc.newValue, tc.clip)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("%s: expected error, got none", tc.name)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", tc.name, err)
		}
		if !kilrl18ApproxEqual(loss, tc.wantLoss, 1e-9) {
			t.Fatalf("%s: loss=%.9f want %.9f", tc.name, loss, tc.wantLoss)
		}
		if !kilrl18ApproxEqual(grad, tc.wantGrad, 1e-9) {
			t.Fatalf("%s: grad=%.9f want %.9f", tc.name, grad, tc.wantGrad)
		}
	}
}
