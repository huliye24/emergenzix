package strategy

import (
	"testing"
	"time"
)

// helper to build a slice of candles with incremental timestamps.
func T900x344buildCandles(vals [][5]float64) []T900x344Candlestick {
	candles := make([]T900x344Candlestick, len(vals))
	start := time.Unix(0, 0)
	for i, v := range vals {
		candles[i] = T900x344Candlestick{
			Timestamp: start.Add(time.Duration(i) * time.Minute),
			Open:      v[0],
			High:      v[1],
			Low:       v[2],
			Close:     v[3],
			Volume:    v[4],
		}
	}
	return candles
}

func TestT900x344SwingHighLow_basic(t *testing.T) {
	vals := [][5]float64{
		{10, 10, 9, 9, 100}, // 0
		{9, 12, 8, 8, 110},  // 1
		{8, 15, 7, 7, 120},  // 2 - swing high
		{7, 11, 6, 6, 130},  // 3
		{6, 9, 5, 5, 140},   // 4
		{5, 8, 3, 3, 150},   // 5 - swing low
		{4, 7, 4, 4, 160},   // 6
	}
	candles := T900x344buildCandles(vals)
	highs, lows := T900x344SwingHighLow(candles, 1)
	if len(highs) != 1 {
		t.Fatalf("expected 1 swing high, got %d", len(highs))
	}
	if len(lows) != 1 {
		t.Fatalf("expected 1 swing low, got %d", len(lows))
	}
	if highs[0].High != 15 || highs[0].Low != 7 {
		t.Fatalf("unexpected swing high: %+v", highs[0])
	}
	if lows[0].High != 8 || lows[0].Low != 3 {
		t.Fatalf("unexpected swing low: %+v", lows[0])
	}
}

func TestT900x344SwingHighLow_edge_cases(t *testing.T) {
	vals := [][5]float64{
		{10, 10, 9, 9, 100},
		{9, 12, 8, 8, 110},
		{8, 15, 7, 7, 120},
	}
	candles := T900x344buildCandles(vals)
	// With n=1, no bars have enough neighbors (len=3, 2*n=2, but first and last excluded)
	highs, lows := T900x344SwingHighLow(candles, 1)
	if len(highs) != 0 || len(lows) != 0 {
		t.Fatalf("expected no swings for tight slice, got %d highs %d lows", len(highs), len(lows))
	}
	// n less than 1 returns nil slices
	heights, lows2 := T900x344SwingHighLow(candles, 0)
	if heights != nil || lows2 != nil {
		t.Fatalf("expected nil slices for n<1, got %v %v", heights, lows2)
	}
}

func TestT900x344SwingHighLow_with_n2(t *testing.T) {
	vals := [][5]float64{
		{10, 10, 9, 9, 100}, // 0
		{9, 12, 8, 8, 110},  // 1
		{8, 15, 7, 7, 120},  // 2
		{7, 11, 6, 6, 130},  // 3
		{6, 9, 5, 5, 140},   // 4
		{5, 8, 3, 3, 150},   // 5
		{4, 7, 4, 4, 160},   // 6
	}
	candles := T900x344buildCandles(vals)
	highs, lows := T900x344SwingHighLow(candles, 2)
	if len(highs) != 1 || len(lows) != 1 {
		t.Fatalf("expected 1 high and 1 low with n=2, got %d highs %d lows", len(highs), len(lows))
	}
	if highs[0].High != 15 {
		t.Fatalf("high swing mismatch with n=2: %+v", highs[0])
	}
	if lows[0].Low != 3 {
		t.Fatalf("low swing mismatch with n=2: %+v", lows[0])
	}
}
