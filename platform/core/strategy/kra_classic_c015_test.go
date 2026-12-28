package strategy

import "testing"

func TestT900x328ReversalRule_ShouldReverse(t *testing.T) {
	rule := T900x328NewReversalRule(30.0) // RSI < 30 for reversal

	tests := []struct {
		name   string
		prices []float64
		rsi    float64
		want   bool
	}{
		{
			name:   "no cross (ascending prices)",
			prices: []float64{10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23},
			rsi:    20,
			want:   false,
		},
		{
			name:   "crossover with low RSI",
			prices: []float64{20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 5, 5, 5, 50},
			rsi:    25,
			want:   true,
		},
		{
			name:   "crossover but high RSI",
			prices: []float64{20, 20, 20, 20, 20, 20, 20, 20, 20, 20, 5, 5, 5, 50},
			rsi:    35,
			want:   false,
		},
		{
			name:   "insufficient data",
			prices: []float64{5, 6},
			rsi:    10,
			want:   false,
		},
	}

	for _, tc := range tests {
		got := rule.ShouldReverse(tc.prices, tc.rsi)
		if got != tc.want {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}
