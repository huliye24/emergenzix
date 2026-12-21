package historical

import "testing"

// table test for various scenarios
func TestFrictionBreakdown_NetAdvantage(t *testing.T) {
	tests := []struct {
		name string
		in   FrictionBreakdown
		want int
	}{
		{
			name: "gross +5, costs +7 => -2",
			in:   FrictionBreakdown{Gross: 5, Fees: 7, Funding: 0, ExecShortfall: 0},
			want: -2,
		},
		{
			name: "received funding of -3 increases net advantage",
			in:   FrictionBreakdown{Gross: 0, Fees: 0, Funding: -3, ExecShortfall: 0},
			want: 3,
		},
		{
			name: "no funding, missing shortfall allowed",
			in:   FrictionBreakdown{Gross: 0, Fees: 2, Funding: 0, ExecShortfall: 5},
			want: -7, // 0 + 0 -2 -5
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.in.NetAdvantage()
			if got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

// Test sign reversal when swapping arms by negating all fields.
func TestFrictionBreakdown_SignReversal(t *testing.T) {
	original := FrictionBreakdown{Gross: 4, Fees: 1, Funding: 2, ExecShortfall: 0}
	rev := FrictionBreakdown{Gross: -original.Gross, Fees: -original.Fees, Funding: -original.Funding, ExecShortfall: -original.ExecShortfall}
	if got, want := original.NetAdvantage(), rev.NetAdvantage(); got != -want {
		t.Fatalf("expected net of original %d to be negative of reversed %d", got, want)
	}
}

func TestFrictionBreakdown_Validate(t *testing.T) {
	// valid case
	if err := (&FrictionBreakdown{Gross: 5, ExecShortfall: 0}).Validate(); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	// invalid: gross with nonzero shortfall
	if err := (&FrictionBreakdown{Gross: 5, ExecShortfall: 3}).Validate(); err == nil {
		t.Fatalf("expected error for nonzero shortfall with gross, got nil")
	}
}
