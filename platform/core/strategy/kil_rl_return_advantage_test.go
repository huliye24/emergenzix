package strategy

import (
	"math"
	"testing"
)

// TestDiscountedReturns verifies discounted return calculations.
func TestKILRL04DiscountedReturns(t *testing.T) {
	tests := []struct {
		name    string
		ep      KILRL04Episode
		gamma   float64
		want    []float64
		wantErr bool
	}{
		{"basic", KILRL04Episode{ID: "e1", Rewards: []float64{1, 2, 3}, Terminals: []bool{false, false, true}}, 0.9, []float64{5.23, 4.7, 3}, false},
		{"gamma0", KILRL04Episode{ID: "e2", Rewards: []float64{1, -2}, Terminals: []bool{false, true}}, 0.0, []float64{1, -2}, false},
		{"missing terminal", KILRL04Episode{ID: "e3", Rewards: []float64{1, 2}, Terminals: []bool{false, false}}, 0.5, nil, true},
		{"gamma out of range", KILRL04Episode{ID: "e4", Rewards: []float64{1}, Terminals: []bool{true}}, 1.1, nil, true},
		{"gamma1", KILRL04Episode{ID: "e5", Rewards: []float64{1, 2, 3}, Terminals: []bool{false, false, true}}, 1.0, []float64{6, 5, 3}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := KILRL04DiscountedReturns(tt.ep, tt.gamma)
			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}
			if err != nil {
				return
			}
			if len(got) != len(tt.want) {
				t.Fatalf("length mismatch: got %d want %d", len(got), len(tt.want))
			}
			for i := range got {
				if !KILRL04closeEnough(got[i], tt.want[i]) {
					t.Fatalf("index %d: got %f want %f", i, got[i], tt.want[i])
				}
			}
		})
	}
}

// TestAdvantages verifies advantage calculations against a baseline.
func TestKILRL04Advantages(t *testing.T) {
	ep := KILRL04Episode{ID: "adv", Rewards: []float64{1, 2, 3}, Terminals: []bool{false, false, true}}
	returns, _ := KILRL04DiscountedReturns(ep, 0.9)
	baseline := []float64{0, 0, 0}
	adv, err := KILRL04Advantages(ep, returns, baseline)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []float64{5.23, 4.7, 3}
	for i := range adv {
		if !KILRL04closeEnough(adv[i], want[i]) {
			t.Fatalf("index %d: got %f want %f", i, adv[i], want[i])
		}
	}
}

// TestAdvantagesWithBaseline verifies correct computation when a non‑zero baseline is provided.
func TestKILRL04AdvantagesWithBaseline(t *testing.T) {
	ep := KILRL04Episode{ID: "adv2", Rewards: []float64{1, 2, 3}, Terminals: []bool{false, false, true}}
	returns, _ := KILRL04DiscountedReturns(ep, 0.9)
	baseline := []float64{1, 1, 1}
	adv, err := KILRL04Advantages(ep, returns, baseline)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []float64{4.23, 3.7, 2}
	for i := range adv {
		if !KILRL04closeEnough(adv[i], want[i]) {
			t.Fatalf("index %d: got %f want %f", i, adv[i], want[i])
		}
	}
}

// TestDiscountedReturnsOverflow ensures that numerical overflow is detected.
func TestKILRL04DiscountedReturnsOverflow(t *testing.T) {
	ep := KILRL04Episode{ID: "ov", Rewards: []float64{math.MaxFloat64, math.MaxFloat64}, Terminals: []bool{false, true}}
	_, err := KILRL04DiscountedReturns(ep, 0.9)
	if err == nil {
		t.Fatalf("expected overflow error, got nil")
	}
}

func KILRL04closeEnough(a, b float64) bool {
	const eps = 1e-2
	return (a-b) < eps && (b-a) < eps
}
