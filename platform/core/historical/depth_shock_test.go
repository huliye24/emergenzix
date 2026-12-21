package historical

import "testing"

func TestDepthShockCompute(t *testing.T) {
	cases := []struct {
		name        string
		levels      []DepthShockLevel
		quantity    int
		retainedPct float64
		want        DepthShockResult
	}{
		{
			name:        "Full depth simple",
			levels:      []DepthShockLevel{{Price: 1.0, Lots: 1}, {Price: 2.0, Lots: 1}},
			quantity:    2,
			retainedPct: 1.0,
			want:        DepthShockResult{Filled: 2, Remaining: 0, Notional: 3},
		},
		{
			name:        "No fill due to retention",
			levels:      []DepthShockLevel{{Price: 1.0, Lots: 1}, {Price: 2.0, Lots: 1}},
			quantity:    2,
			retainedPct: 0.5,
			want:        DepthShockResult{Filled: 0, Remaining: 2, Notional: 0},
		},
		{
			name:        "Partial floors retain 25%",
			levels:      []DepthShockLevel{{Price: 1.0, Lots: 10}, {Price: 2.0, Lots: 10}},
			quantity:    8,
			retainedPct: 0.25,
			want:        DepthShockResult{Filled: 4, Remaining: 4, Notional: 6},
		},
		{
			name:        "Large quantity partial fill",
			levels:      []DepthShockLevel{{Price: 1.0, Lots: 3}},
			quantity:    10,
			retainedPct: 1.0,
			want:        DepthShockResult{Filled: 3, Remaining: 7, Notional: 3},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got, err := DepthShockCompute(tc.levels, tc.quantity, tc.retainedPct)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %+v; want %+v", got, tc.want)
			}
		})
	}
}

func TestDepthShockErrors(t *testing.T) {
	// Empty levels
	if _, err := DepthShockCompute(nil, 1, 1.0); err == nil {
		t.Fatalf("expected error for empty levels")
	}

	// Negative quantity
	if _, err := DepthShockCompute([]DepthShockLevel{{Price: 1, Lots: 1}}, -5, 1.0); err == nil {
		t.Fatalf("expected error for negative quantity")
	}

	// Invalid retainedPct
	if _, err := DepthShockCompute([]DepthShockLevel{{Price: 1, Lots: 1}}, 1, -0.1); err == nil {
		t.Fatalf("expected error for negative retainedPct")
	}
	if _, err := DepthShockCompute([]DepthShockLevel{{Price: 1, Lots: 1}}, 1, 1.1); err == nil {
		t.Fatalf("expected error for retainedPct > 1")
	}
}

func TestFullDepthMatchesControl(t *testing.T) {
	levels := []DepthShockLevel{{Price: 1.0, Lots: 5}, {Price: 2.0, Lots: 5}}
	qty := 8

	// Control full depth calculation
	control, _ := DepthShockCompute(levels, qty, 1.0)

	// Stress tests with 25% and 50% should not exceed control fill
	for _, pct := range []float64{0.25, 0.5} {
		got, _ := DepthShockCompute(levels, qty, pct)
		if got.Filled > control.Filled {
			t.Fatalf("filled %d exceeds full depth %d for pct %v", got.Filled, control.Filled, pct)
		}
	}
}
