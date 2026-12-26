package strategy

import "testing"

func TestDetectEngulfing(t *testing.T) {
	tests := []struct {
		name   string
		prev   Candle
		curr   Candle
		expect bool
		ptype  PatternType
	}{
		{
			name:   "body engulf only",
			prev:   Candle{Open: 1.0, High: 2.0, Low: 0.8, Close: 1.5},
			curr:   Candle{Open: 0.9, High: 1.8, Low: 0.9, Close: 1.6},
			expect: true,
			ptype:  PatternBodyEngulf,
		},
		{
			name:   "full range engulf",
			prev:   Candle{Open: 1.5, High: 2.0, Low: 1.0, Close: 1.2},
			curr:   Candle{Open: 0.5, High: 3.0, Low: 0.5, Close: 2.5},
			expect: true,
			ptype:  PatternFullRangeEngulf,
		},
		{
			name:   "no engulf",
			prev:   Candle{Open: 1.0, High: 1.8, Low: 0.5, Close: 1.4},
			curr:   Candle{Open: 1.5, High: 2.2, Low: 1.0, Close: 1.9},
			expect: false,
			ptype:  PatternNone,
		},
		{
			name:   "equal boundaries - no engulf",
			prev:   Candle{Open: 1.0, High: 1.5, Low: 0.5, Close: 1.2},
			curr:   Candle{Open: 1.0, High: 1.5, Low: 0.5, Close: 1.3},
			expect: false,
			ptype:  PatternNone,
		},
		{
			name:   "body engulf but also full range - full range wins",
			prev:   Candle{Open: 1.0, High: 1.5, Low: 0.5, Close: 1.4},
			curr:   Candle{Open: 0.4, High: 2.0, Low: 0.3, Close: 1.8},
			expect: true,
			ptype:  PatternFullRangeEngulf,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, p := DetectEngulfing(tc.prev, tc.curr)
			if got != tc.expect || p != tc.ptype {
				t.Fatalf("unexpected result: got=%v p=%v expected=%v %v", got, p, tc.expect, tc.ptype)
			}
		})
	}
}
