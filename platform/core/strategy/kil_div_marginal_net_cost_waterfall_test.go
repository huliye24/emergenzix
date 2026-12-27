package strategy

import "testing"

func TestKILDIV07ComputeKildiv07Waterfall(t *testing.T) {
	tests := []struct {
		name     string
		gross    float64
		fee      float64
		slippage float64
		funding  float64
		wantNet  float64
	}{
		{
			name:     "standard case",
			gross:    1000.0,
			fee:      10.0,
			slippage: 2.0,
			funding:  5.0,
			wantNet:  993.0,
		},
		{
			name:     "zero net due to costs",
			gross:    15.0,
			fee:      5.0,
			slippage: 5.0,
			funding:  -5.0,
			wantNet:  0.0,
		},
		{
			name:     "negative net",
			gross:    100.0,
			fee:      200.0,
			slippage: 10.0,
			funding:  0.0,
			wantNet:  -110.0,
		},
		{
			name:     "fractional values",
			gross:    123.45,
			fee:      7.89,
			slippage: 0.12,
			funding:  1.23,
			wantNet:  116.67,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := KILDIV07ComputeKildiv07Waterfall(tt.gross, tt.fee, tt.slippage, tt.funding)
			if r.Gross != tt.gross {
				t.Fatalf("Gross mismatch: got %v want %v", r.Gross, tt.gross)
			}
			if r.Fee != tt.fee {
				t.Fatalf("Fee mismatch: got %v want %v", r.Fee, tt.fee)
			}
			if r.Slippage != tt.slippage {
				t.Fatalf("Slippage mismatch: got %v want %v", r.Slippage, tt.slippage)
			}
			if r.Funding != tt.funding {
				t.Fatalf("Funding mismatch: got %v want %v", r.Funding, tt.funding)
			}
			if r.Net != tt.wantNet {
				t.Fatalf("Net mismatch: got %v want %v", r.Net, tt.wantNet)
			}
		})
	}
}
