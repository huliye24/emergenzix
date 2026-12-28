package strategy

import "testing"

func TestKRAC066Classify(t *testing.T) {
	tests := []struct {
		name   string
		prev   KRAC066Snapshot
		curr   KRAC066Snapshot
		expect KRAC066PositionChange
	}{
		{
			name:   "Increase OI",
			prev:   KRAC066Snapshot{OI: 100, Volume: 200},
			curr:   KRAC066Snapshot{OI: 110, Volume: 200},
			expect: KRAC066PositionChangeIncrease,
		},
		{
			name:   "Deleverage OI",
			prev:   KRAC066Snapshot{OI: 100, Volume: 200},
			curr:   KRAC066Snapshot{OI: 90, Volume: 200},
			expect: KRAC066PositionChangeDeleverage,
		},
		{
			name:   "Turnover with no OI change",
			prev:   KRAC066Snapshot{OI: 100, Volume: 200},
			curr:   KRAC066Snapshot{OI: 100, Volume: 250},
			expect: KRAC066PositionChangeTurnover,
		},
		{
			name:   "Unchanged OI and volume",
			prev:   KRAC066Snapshot{OI: 100, Volume: 200},
			curr:   KRAC066Snapshot{OI: 100, Volume: 200},
			expect: KRAC066PositionChangeUnchanged,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := KRAC066Classify(tc.prev, tc.curr)
			if got != tc.expect {
				t.Fatalf("expected %v, got %v", tc.expect, got)
			}
		})
	}
}
