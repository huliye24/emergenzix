package historical

import (
	"errors"
	"reflect"
	"testing"
)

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

func originalAttributeLatency(rows []LatencyRow) (LatencyDelta, error) {
	var delta LatencyDelta
	if len(rows) == 0 {
		return delta, errors.New("no latency rows provided")
	}
	var pairID, symbol string
	values := make(map[string]int64, 4)
	for idx, r := range rows {
		if r.PairID == "" {
			return delta, errors.New("PairID is required")
		}
		if r.Symbol == "" {
			return delta, errors.New("Symbol is required")
		}
		if r.NetBP < -1_000_000 || r.NetBP > 1_000_000 {
			return delta, errors.New("NetBP out of range")
		}
		if r.Outcome != "filled" && r.Outcome != "no_fill" && r.Outcome != "skip" {
			return delta, errors.New("unknown outcome")
		}
		if (r.Outcome == "no_fill" || r.Outcome == "skip") && r.NetBP != 0 {
			return delta, errors.New("no_fill or skip must have NetBP zero")
		}
		if idx == 0 {
			pairID, symbol = r.PairID, r.Symbol
		} else if r.PairID != pairID || r.Symbol != symbol {
			return delta, errors.New("mixed PairID or Symbol")
		}
		key := r.Arm + r.Delay
		switch key {
		case "BF", "BS", "CF", "CS":
		default:
			return delta, errors.New("unknown Arm or Delay combination")
		}
		if _, exists := values[key]; exists {
			return delta, errors.New("duplicate Arm+Delay combination")
		}
		// No dropped rows: a no_fill/skip is the observed zero outcome.
		values[key] = r.NetBP
	}
	if len(values) != 4 {
		return delta, errors.New("exactly four rows required")
	}
	delta.FastBP = values["CF"] - values["BF"]
	delta.SlowBP = values["CS"] - values["BS"]
	delta.DecayBP = delta.FastBP - delta.SlowBP
	return delta, nil
}

func latencyBenchRows() []LatencyRow {
	return []LatencyRow{
		{"p", "BTC", "B", "F", "filled", -1000000}, {"p", "BTC", "B", "S", "skip", 0}, {"p", "BTC", "C", "F", "filled", 1000000}, {"p", "BTC", "C", "S", "no_fill", 0},
	}
}
func TestAttributeLatencyReference(t *testing.T) {
	rows := latencyBenchRows()
	check := func(r []LatencyRow) {
		t.Helper()
		old := append([]LatencyRow(nil), r...)
		want, we := originalAttributeLatency(r)
		got, ge := AttributeLatency(r)
		if got != want || (we == nil) != (ge == nil) || (we != nil && we.Error() != ge.Error()) || !reflect.DeepEqual(old, r) {
			t.Fatalf("got %+v %v want %+v %v rows=%v", got, ge, want, we, r)
		}
	}
	var permutations func(int)
	permutations = func(i int) {
		if i == len(rows) {
			check(rows)
			return
		}
		for j := i; j < len(rows); j++ {
			rows[i], rows[j] = rows[j], rows[i]
			permutations(i + 1)
			rows[i], rows[j] = rows[j], rows[i]
		}
	}
	permutations(0)
	check(nil)
	check(rows[:3])
	check(append(append([]LatencyRow{}, rows...), rows[0]))
	for _, mut := range []func(*LatencyRow){func(r *LatencyRow) { r.PairID = "x" }, func(r *LatencyRow) { r.Symbol = "x" }, func(r *LatencyRow) { r.Outcome = "unknown" }, func(r *LatencyRow) { r.NetBP = 1000001 }, func(r *LatencyRow) { r.Arm = "BF"; r.Delay = "" }, func(r *LatencyRow) { r.Arm = "B"; r.Delay = "F" }, func(r *LatencyRow) { r.Symbol = "" }, func(r *LatencyRow) { r.PairID = "" }, func(r *LatencyRow) { r.Outcome = "skip" }} {
		r := latencyBenchRows()
		mut(&r[2])
		check(r)
	}
}

var latencyBenchResult LatencyDelta

func BenchmarkAttributeLatencyFour(b *testing.B) {
	rows := latencyBenchRows()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		v, e := AttributeLatency(rows)
		if e != nil {
			b.Fatal(e)
		}
		latencyBenchResult = v
	}
}
