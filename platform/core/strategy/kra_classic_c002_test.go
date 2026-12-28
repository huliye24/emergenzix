package strategy

import "testing"

func TestKRAC002TurtleClassicC002_LongBreakout(t *testing.T) {
	// Simple ascending series should trigger a long breakout at the
	// point where a new maximum is seen beyond the lookback window.
	prices := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	// Use a 3‑period lookback for both high and low to keep the
	// test minimal.
	strat := KRAC002NewTurtleClassicC002(3, 3)

	signals := strat.DetectSignals(prices)

	// Expect a single long at index 4 (price 5 > high of [1,2,3,4]=4)
	if len(signals) != 1 {
		t.Fatalf("expected 1 signal, got %d", len(signals))
	}
	if got := signals[0]; got.Index != 4 || got.Type != KRAC002LongSignal {
		t.Fatalf("unexpected signal %+v", got)
	}
}

func TestKRAC002TurtleClassicC002_ShortBreakout(t *testing.T) {
	// Descending series should trigger a short breakout when the
	// price falls below the low of the past lookback window.
	prices := []float64{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}
	strat := KRAC002NewTurtleClassicC002(3, 3)

	signals := strat.DetectSignals(prices)

	// Expect a single short at index 4 (price 6 < low of [10,9,8,7]=7)
	if len(signals) != 1 {
		t.Fatalf("expected 1 signal, got %d", len(signals))
	}
	if got := signals[0]; got.Index != 4 || got.Type != KRAC002ShortSignal {
		t.Fatalf("unexpected signal %+v", got)
	}
}

func TestKRAC002TurtleClassicC002_NoBreakout(t *testing.T) {
	prices := []float64{1, 2, 1.5, 2.5, 2, 2.1, 2.05, 2.15}
	strat := KRAC002NewTurtleClassicC002(3, 3)

	signals := strat.DetectSignals(prices)
	if len(signals) != 0 {
		t.Fatalf("expected no signals, got %d", len(signals))
	}
}

// End of file
