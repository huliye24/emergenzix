package historical

import (
	"math"
	"testing"
)

func TestME25DecomposeOI(t *testing.T) {
	tests := []struct {
		name           string
		q0, q1         int64
		price0, price1 float64
		wantDeltaQ     int64
		wantDeltaP     float64
	}{
		{"full_change", 100, 150, 10, 12, 50, 2},
		{"only_price", 100, 100, 10, 12, 0, 2},
		{"only_qty", 100, 150, 10, 10, 50, 0},
		{"zero_oi", 0, 0, 10, 12, 0, 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := ME25DecomposeOI(tc.q0, tc.q1, tc.price0, tc.price1)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.DeltaQ != tc.wantDeltaQ {
				t.Errorf("DeltaQ %d, want %d", res.DeltaQ, tc.wantDeltaQ)
			}
			if math.Abs(res.DeltaP-tc.wantDeltaP) > 1e-9 {
				t.Errorf("DeltaP %f, want %f", res.DeltaP, tc.wantDeltaP)
			}
			if !res.Consistent {
				t.Errorf("consistent flag false, total %f", res.Total)
			}
		})
	}
}

// Test negative price triggers error
func TestME25DecomposeOINegativePrice(t *testing.T) {
	_, err := ME25DecomposeOI(100, 150, 10, -5)
	if err == nil {
		t.Fatalf("expected error for negative price")
	}
}

// Test negative quantity triggers error
func TestME25DecomposeIONegativeQty(t *testing.T) {
	_, err := ME25DecomposeOI(-10, 150, 10, 12)
	if err == nil {
		t.Fatalf("expected error for negative quantity")
	}
}
