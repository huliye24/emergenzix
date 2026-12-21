package historical

import "testing"

func TestAttributeLatency(t *testing.T) {
	tests := []struct {
		name    string
		rows    []LatencyRow
		want    LatencyDelta
		wantErr bool
	}{
		{"normal", []LatencyRow{{"PID", "BTC", "B", "F", "filled", 8}, {"PID", "BTC", "B", "S", "filled", 3}, {"PID", "BTC", "C", "F", "filled", 10}, {"PID", "BTC", "C", "S", "filled", 1}}, LatencyDelta{2, -2, 4}, false},
		{"zero_filled", []LatencyRow{{"PID", "BTC", "B", "F", "filled", 0}, {"PID", "BTC", "B", "S", "filled", 0}, {"PID", "BTC", "C", "F", "filled", 0}, {"PID", "BTC", "C", "S", "filled", 0}}, LatencyDelta{0, 0, 0}, false},
		{"shuffled", []LatencyRow{{"PID", "BTC", "C", "S", "filled", 1}, {"PID", "BTC", "B", "F", "filled", 8}, {"PID", "BTC", "C", "F", "filled", 10}, {"PID", "BTC", "B", "S", "filled", 3}}, LatencyDelta{2, -2, 4}, false},
		{"swapped_arm", []LatencyRow{{"PID", "BTC", "B", "F", "filled", 10}, {"PID", "BTC", "B", "S", "filled", 1}, {"PID", "BTC", "C", "F", "filled", 8}, {"PID", "BTC", "C", "S", "filled", 3}}, LatencyDelta{-2, 2, -4}, false},
		{"different_symbol", []LatencyRow{{"PID", "ETH", "B", "F", "filled", 8}, {"PID", "ETH", "B", "S", "filled", 3}, {"PID", "ETH", "C", "F", "filled", 10}, {"PID", "ETH", "C", "S", "filled", 1}}, LatencyDelta{2, -2, 4}, false},
		{"no_fill_zero", []LatencyRow{{"PID", "BTC", "B", "F", "no_fill", 0}, {"PID", "BTC", "B", "S", "filled", 3}, {"PID", "BTC", "C", "F", "filled", 10}, {"PID", "BTC", "C", "S", "filled", 1}}, LatencyDelta{10, -2, 12}, false},
		{"skip_zero", []LatencyRow{{"PID", "BTC", "B", "F", "filled", 8}, {"PID", "BTC", "B", "S", "filled", 3}, {"PID", "BTC", "C", "F", "skip", 0}, {"PID", "BTC", "C", "S", "filled", 1}}, LatencyDelta{-8, -2, -6}, false},
		{"missing_row", []LatencyRow{{"PID", "BTC", "B", "F", "filled", 8}, {"PID", "BTC", "B", "S", "filled", 3}, {"PID", "BTC", "C", "F", "filled", 10}}, LatencyDelta{}, true},
		{"unknown_arm", []LatencyRow{{"PID", "BTC", "X", "F", "filled", 8}, {"PID", "BTC", "B", "S", "filled", 3}, {"PID", "BTC", "C", "F", "filled", 10}, {"PID", "BTC", "C", "S", "filled", 1}}, LatencyDelta{}, true},
		{"duplicate", []LatencyRow{{"PID", "BTC", "B", "F", "filled", 8}, {"PID", "BTC", "B", "F", "filled", 8}, {"PID", "BTC", "C", "F", "filled", 10}, {"PID", "BTC", "C", "S", "filled", 1}}, LatencyDelta{}, true},
		{"out_of_range", []LatencyRow{{"PID", "BTC", "B", "F", "filled", 8}, {"PID", "BTC", "B", "S", "filled", 3}, {"PID", "BTC", "C", "F", "filled", 1_000_001}, {"PID", "BTC", "C", "S", "filled", 1}}, LatencyDelta{}, true},
		{"nonfilled_nonzero", []LatencyRow{{"PID", "BTC", "B", "F", "no_fill", 1}, {"PID", "BTC", "B", "S", "filled", 3}, {"PID", "BTC", "C", "F", "filled", 10}, {"PID", "BTC", "C", "S", "filled", 1}}, LatencyDelta{}, true},
		{"empty_pair", []LatencyRow{{"", "BTC", "B", "F", "filled", 8}, {"", "BTC", "B", "S", "filled", 3}, {"", "BTC", "C", "F", "filled", 10}, {"", "BTC", "C", "S", "filled", 1}}, LatencyDelta{}, true},
	}
	for _, tc := range tests {
		got, err := AttributeLatency(tc.rows)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("%s: expected error, got %+v", tc.name, got)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", tc.name, err)
		}
		if got != tc.want {
			t.Fatalf("%s: expected %+v, got %+v", tc.name, tc.want, got)
		}
	}
}
